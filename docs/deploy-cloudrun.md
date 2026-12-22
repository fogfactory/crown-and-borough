# Cloud Run Deployment

This runbook covers the one-time Google Cloud and Firebase setup for the
production workflow in [`.github/workflows/deploy-cloudrun.yml`](../.github/workflows/deploy-cloudrun.yml).
The workflow uses GitHub Actions OIDC and Workload Identity Federation (WIF).
It never needs a service-account key file.

Cloud Run is public at the infrastructure layer so that the browser can load
the application. The Go API still requires a Firebase ID token for profiles,
games, invitations, and orders. Firestore is the only hosted game persistence;
the container has no volume or local game database.

## Deployment Model

The workflow has one production promotion path:

- A `v*` tag builds the image, deploys the versioned Firestore rules and
  indexes, creates a Cloud Run candidate with no service traffic, runs an HTTPS
  smoke test against its `smoke` tag URL, and routes 100% of traffic to the
  exact image digest only after the smoke test passes. It then deploys the
  Firebase Hosting frontend and smoke-tests the memorable Hosting URL.

The `main` branch and the `develop` branch do not deploy by themselves. A
release tag is created by release-please after its release pull request has
been reviewed and merged. The deploy workflow intentionally has no manual
dispatch path, so every production deployment has a SemVer tag and release
notes.

The first Cloud Run deployment is the exception required by the Cloud Run CLI:
`--no-traffic` is not accepted while creating a new service. The first revision
is therefore created with normal traffic and smoke-tested at the public service
URL. Every later deployment uses the no-traffic `smoke` tag flow described above.

The initial service settings are `min-instances=0`, `max-instances=1`, one CPU,
`512Mi` memory, and concurrency `80`. These settings control the initial cost;
the Firestore transactions and conditional commits must remain correct if the
instance limit is increased later.

Games with a turn rhythm are resolved at their deadline by a sweeper inside the
server process: at startup, every 30 seconds while the instance lives, and when
a game is read. It sends no request to itself, so `min-instances=0` still lets
the service scale to zero; with no running instance and no visitor, an overdue
turn is resolved at the next instance start.

## Prerequisites

Install and authenticate the following tools locally:

- Google Cloud CLI with permission to manage project services, IAM, Artifact
  Registry, Cloud Run, Firestore, and Firebase configuration.
- Firebase CLI, authenticated with `firebase login` if the project is not
  already associated with Firebase.
- GitHub CLI with repository administration permission, or equivalent access to
  repository Actions variables.

Choose a GCP project, a Cloud Run region, and a Firestore location. The example
below uses `europe-west1`; replace it when the project requires another region.
Cloud Run and Firestore may use different supported locations, but the selected
Firestore location cannot be changed after the database is created.

```bash
export PROJECT_ID="replace-with-gcp-project-id"
export REGION="europe-west1"
export FIRESTORE_LOCATION="europe-west1"
export AR_REPOSITORY="crown-and-borough"
export CLOUD_RUN_SERVICE="crown-and-borough"
export RUNTIME_SA_NAME="crown-and-borough-runtime"
export DEPLOYER_SA_NAME="crown-and-borough-deployer"
export GITHUB_REPOSITORY="fogfactory/crown-and-borough"

gcloud config set project "$PROJECT_ID"
```

Do not put these values in Go code or in the Dockerfile. They are supplied to
the workflow through GitHub variables.

## Project And APIs

If the Firebase project does not exist yet, create or select the GCP project
first and associate it with Firebase in the Firebase console. For an existing
GCP project, this command can be used when the Firebase project association is
not present:

```bash
firebase projects:addfirebase "$PROJECT_ID"
```

The command may report that the project is already a Firebase project. That is
safe; do not create a second project for the same deployment.

Enable the APIs used by the workflow, Cloud Run, Firebase Admin SDK, and
Firestore:

```bash
gcloud services enable \
  artifactregistry.googleapis.com \
  cloudresourcemanager.googleapis.com \
  firestore.googleapis.com \
  firebase.googleapis.com \
  firebasehosting.googleapis.com \
  iam.googleapis.com \
  iamcredentials.googleapis.com \
  identitytoolkit.googleapis.com \
  run.googleapis.com \
  serviceusage.googleapis.com \
  --project "$PROJECT_ID"
```

Confirm the result before continuing:

```bash
gcloud services list --enabled --project "$PROJECT_ID" \
  --filter='name:(artifactregistry.googleapis.com firestore.googleapis.com run.googleapis.com identitytoolkit.googleapis.com firebasehosting.googleapis.com iam.googleapis.com serviceusage.googleapis.com)'
```

## Firestore

Check the databases before creating anything. The MVP expects the default
Firestore Native database and must not create a second database by accident:

```bash
gcloud firestore databases list --project "$PROJECT_ID"
```

If `(default)` is not listed, create it once:

```bash
gcloud firestore databases create \
  --database="(default)" \
  --location="$FIRESTORE_LOCATION" \
  --type=firestore-native \
  --project="$PROJECT_ID"
```

The repository already versions [`firestore.rules`](../firestore.rules),
[`firestore.indexes.json`](../firestore.indexes.json), and their Firebase CLI
mapping in [`firebase.json`](../firebase.json). The deployment workflow applies
the rules and indexes before it creates the Cloud Run candidate.

## Artifact Registry

Create one Docker repository in the selected region. The `describe` guard makes
this command safe to rerun:

```bash
gcloud artifacts repositories describe "$AR_REPOSITORY" \
  --location="$REGION" \
  --project="$PROJECT_ID" >/dev/null 2>&1 || \
gcloud artifacts repositories create "$AR_REPOSITORY" \
  --repository-format=docker \
  --location="$REGION" \
  --description="Crown and Borough production images" \
  --project="$PROJECT_ID"
```

The workflow deploys the pushed image by digest, not by a mutable tag. The
commit SHA tag is used for discovery and auditability only. If immutable tags
are enabled for the repository, do not rerun a release that would try to push
an already-existing SHA tag; promote the existing digest or use a new commit.

## Service Accounts

Use separate service accounts for GitHub Actions and the running Cloud Run
container. The deployer can publish and deploy, while the runtime account can
read and write the application data.

Create the accounts if they do not already exist:

```bash
gcloud iam service-accounts create "$RUNTIME_SA_NAME" \
  --display-name="Crown and Borough Cloud Run runtime" \
  --project="$PROJECT_ID"

gcloud iam service-accounts create "$DEPLOYER_SA_NAME" \
  --display-name="Crown and Borough GitHub deployer" \
  --project="$PROJECT_ID"

export RUNTIME_SA="$RUNTIME_SA_NAME@$PROJECT_ID.iam.gserviceaccount.com"
export DEPLOYER_SA="$DEPLOYER_SA_NAME@$PROJECT_ID.iam.gserviceaccount.com"
```

Grant the runtime account only the application roles. `roles/datastore.user`
is the Firestore Native client role; `roles/firebaseauth.admin` is needed by
the Admin SDK for Firebase ID-token verification, including the revoked-token
check used by the server. `roles/serviceusage.serviceUsageConsumer` allows the
client libraries to consume the enabled APIs:

```bash
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$RUNTIME_SA" \
  --role="roles/datastore.user"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$RUNTIME_SA" \
  --role="roles/firebaseauth.admin"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$RUNTIME_SA" \
  --role="roles/serviceusage.serviceUsageConsumer"
```

Grant the deployer the roles needed by the workflow. It must be able to deploy
Cloud Run, push Artifact Registry images, deploy Firebase rules and indexes,
and impersonate the runtime account:

```bash
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$DEPLOYER_SA" \
  --role="roles/run.admin"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$DEPLOYER_SA" \
  --role="roles/artifactregistry.writer"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$DEPLOYER_SA" \
  --role="roles/firebase.admin"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$DEPLOYER_SA" \
  --role="roles/serviceusage.serviceUsageConsumer"
gcloud iam service-accounts add-iam-policy-binding "$RUNTIME_SA" \
  --member="serviceAccount:$DEPLOYER_SA" \
  --role="roles/iam.serviceAccountUser" \
  --project="$PROJECT_ID"
```

If the organization does not allow the broad `roles/firebase.admin` role, use
the organization's approved equivalent for Firebase Rules and Firestore index
deployment and verify it with a dry run before adding the workflow variables.
Do not grant the runtime account deployer permissions.

## Workload Identity Federation

Create a global WIF pool and an OIDC provider restricted to this repository and
to `v*` tags. The condition prevents an unrelated GitHub repository or a
non-release branch from impersonating the deployer account:

```bash
export WIF_POOL_ID="github-actions"
export WIF_PROVIDER_ID="github"
export PROJECT_NUMBER="$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')"

gcloud iam workload-identity-pools create "$WIF_POOL_ID" \
  --location=global \
  --display-name="GitHub Actions" \
  --project="$PROJECT_ID"

gcloud iam workload-identity-pools providers create-oidc "$WIF_PROVIDER_ID" \
  --location=global \
  --workload-identity-pool="$WIF_POOL_ID" \
  --display-name="GitHub Actions OIDC" \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.ref=assertion.ref" \
  --attribute-condition="assertion.repository == '$GITHUB_REPOSITORY' && assertion.ref.startsWith('refs/tags/v')" \
  --project="$PROJECT_ID"

export WIF_PROVIDER="projects/$PROJECT_NUMBER/locations/global/workloadIdentityPools/$WIF_POOL_ID/providers/$WIF_PROVIDER_ID"
export WIF_MEMBER="principalSet://iam.googleapis.com/projects/$PROJECT_NUMBER/locations/global/workloadIdentityPools/$WIF_POOL_ID/attribute.repository/$GITHUB_REPOSITORY"

gcloud iam service-accounts add-iam-policy-binding "$DEPLOYER_SA" \
  --member="$WIF_MEMBER" \
  --role="roles/iam.workloadIdentityUser" \
  --project="$PROJECT_ID"
```

The workflow's `permissions` block grants `id-token: write` and does not create
or upload a JSON key. The WIF provider resource name and deployer service
account email are identifiers, not secrets.

If a pool or provider already exists, inspect it instead of creating a second
one:

```bash
gcloud iam workload-identity-pools describe "$WIF_POOL_ID" \
  --location=global --project="$PROJECT_ID"
gcloud iam workload-identity-pools providers describe "$WIF_PROVIDER_ID" \
  --workload-identity-pool="$WIF_POOL_ID" \
  --location=global --project="$PROJECT_ID"
```

## Firebase Authentication

In the Firebase console for this project:

1. Create a Web app if one does not exist.
2. Copy the Web configuration values `apiKey`, `authDomain`, `projectId`, and
   `appId`. These values are public and are injected into the Vite build.
3. Open Authentication, enable the Email/Password provider, and enable the
   Email link (passwordless sign-in) option.
4. Add `localhost` and the deployed Cloud Run hostname to Authorized domains.
   Add a custom application domain too if one will be used.

## Firebase Hosting

Firebase Hosting provides the memorable free project URL
`https://crown-and-borough.web.app`. It serves the compiled Vite frontend from
`web/dist` and rewrites `/api/**` and `/healthz/ready` to the Cloud Run service.
Firestore, Firebase Auth, and the game state remain in the existing project;
Hosting is only the browser-facing frontend and proxy layer.

The repository configuration pins the Hosting site to `crown-and-borough` and
the Cloud Run service to `crown-and-borough` in `europe-west9`. Confirm the
Hosting site exists before the first release deployment:

```bash
firebase login
firebase hosting:sites:list --project crown-and-borough
```

If the site is not listed, create it once:

```bash
firebase hosting:sites:create crown-and-borough --project crown-and-borough
```

The site ID must remain `crown-and-borough` for the free URL above. If Firebase
reports that the site already exists, do not create a second site; inspect it
with `firebase hosting:sites:list` and continue.

Before release, verify that `crown-and-borough.web.app` is also present in
Firebase Authentication **Authorized domains**. The email-link continuation
uses the browser's current origin, so this domain must be authorized even while
the backend `PUBLIC_APP_URL` variable still points to the Cloud Run URL.

## Authorized Game Creators

The hosted API fails closed: an authenticated account may create a game only
when its verified Firebase ID token contains the boolean custom claim
`game_creator: true`. The server does not use a production email environment
variable or trust an email supplied by the browser. Joining an existing game
continues to use the invitation and membership flow.

### Account Creation

The email-link flow documented in the [Firebase Web email-link
guide](https://firebase.google.com/docs/auth/web/email-link-auth?hl=fr&authuser=0)
creates the Firebase Auth account when the user completes the first sign-in
link. There is no separate account-creation step in Crown & Borough:

1. Enable **Email/Password > Email link (passwordless sign-in)** in Firebase
   Authentication.
2. The user enters their email on the application sign-in page.
3. The user opens the link in the same browser and completes sign-in.
4. The user then appears in Firebase Console > Authentication > Users.

The Auth emulator follows the same flow. Its generated links are visible in
the Emulator UI or with `make compose-logs`.

### Production Claim

Firebase Console can configure providers and list Auth users, but it has no UI
for editing custom claims. The basic Firebase CLI also has no supported command
for setting a custom claim. Use the Firebase Admin SDK once the user has
completed email-link sign-in. This is a one-off administrative command, not a
new CLI binary for the application.

From a temporary directory, install the Admin SDK and authenticate Application
Default Credentials:

```bash
mkdir -p /tmp/crown-and-borough-auth-admin
cd /tmp/crown-and-borough-auth-admin
npm init -y
npm install firebase-admin
gcloud auth application-default login
export FIREBASE_PROJECT_ID="$PROJECT_ID"
```

Grant or revoke the claim by passing the real email address and an optional
`revoke` argument:

```bash
node - "creator@example.com" <<'NODE'
const admin = require('firebase-admin');

const email = process.argv[2];
const revoke = process.argv[3] === 'revoke';
const app = admin.initializeApp({
  credential: admin.credential.applicationDefault(),
  projectId: process.env.FIREBASE_PROJECT_ID,
});

(async () => {
  const user = await app.auth().getUserByEmail(email);
  const claims = { ...(user.customClaims || {}) };
  if (revoke) delete claims.game_creator;
  else claims.game_creator = true;
  await app.auth().setCustomUserClaims(user.uid, claims);
  console.log(`${revoke ? 'revoked' : 'granted'} game_creator for ${email}`);
})().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
NODE

# Revoke the same account later:
node - "creator@example.com" revoke <<'NODE'
const admin = require('firebase-admin');
const email = process.argv[2];
const app = admin.initializeApp({
  credential: admin.credential.applicationDefault(),
  projectId: process.env.FIREBASE_PROJECT_ID,
});
(async () => {
  const user = await app.auth().getUserByEmail(email);
  const claims = { ...(user.customClaims || {}) };
  delete claims.game_creator;
  await app.auth().setCustomUserClaims(user.uid, claims);
})().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
NODE
```

The Cloud Run runtime service account already has the Firebase Auth Admin
permission required by the server, but that permission is not exposed to the
browser. After a claim change, a newly completed email-link sign-in forces an
ID-token refresh in the application. An already signed-in browser must sign
out and sign in again, or otherwise refresh its Firebase ID token, before the
claim change is visible to the API.

For repeated local administration, the repository provides the isolated helper
at `scripts/grant-game-creator`. It uses Application Default Credentials and is
excluded from the production Docker build:

```bash
cd scripts/grant-game-creator
npm ci
gcloud auth application-default login
FIREBASE_PROJECT_ID=crown-and-borough npm run grant -- <email>
FIREBASE_PROJECT_ID=crown-and-borough npm run grant -- <email> revoke
```

The inline Node snippet above remains available as an alternative. The helper
preserves all existing custom claims and changes only `game_creator`.

### Periodic Review

Review the accounts holding `game_creator` every quarter (January, April,
July, October). List the accounts that hold the claim, then revoke every
account that no longer needs it with the `revoke` command above:

```bash
node - <<'NODE'
const admin = require('firebase-admin');
const app = admin.initializeApp({
  credential: admin.credential.applicationDefault(),
  projectId: process.env.FIREBASE_PROJECT_ID,
});
(async () => {
  let pageToken;
  do {
    const page = await app.auth().listUsers(1000, pageToken);
    for (const user of page.users) {
      if (user.customClaims?.game_creator === true) console.log(user.email);
    }
    pageToken = page.pageToken;
  } while (pageToken);
})().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
NODE
```

Trace each review in a private GitHub issue titled `ops(auth): game_creator
review YYYY-Qn`, recording only the review date, the number of accounts
reviewed, and the number revoked. Do not record email addresses or UIDs in the
issue. An account revoked by the review loses the ability to create games as
soon as its ID token is refreshed (at most one hour later, or at the next
sign-in); this behavior is covered by
`TestGamesHandlerRevokedCreatorClaimDeniedAfterTokenRefresh`.

The identity that administers claims (the operator's Application Default
Credentials, or the Firebase Auth Admin role) is distinct from the Cloud Run
runtime service account and is never exposed to the browser; keep the two
sets of permissions separate when granting roles.

### Emulator Creator

The emulator intentionally uses a local-only email allowlist so the flow can
be tested without custom-claim administration. `make run-online` and
`make compose-up` start the server with:

```text
ALLOWED_CREATOR_EMAILS=admin@mail.com
```

Sign in to the local application as `admin@mail.com`, open the generated link
from the Auth Emulator UI, and create a game. A different emulator email is
authenticated normally but receives `403 creator_not_allowed` when it tries
to create one. This variable is ignored outside Firebase emulator mode and is
not part of the hosted deployment configuration.

With no emulator allowlist and no `game_creator` claim, nobody can create a
game. This fail-closed behavior prevents an accidental public deployment from
turning every authenticated account into a game creator.

The first Cloud Run deployment can derive its `run.app` URL automatically. Get
the resulting URL with:

```bash
export PUBLIC_APP_URL="$(gcloud run services describe "$CLOUD_RUN_SERVICE" \
  --region="$REGION" --project="$PROJECT_ID" --format='value(status.url)')"
printf '%s\n' "$PUBLIC_APP_URL"
```

Add the hostname without the scheme to Firebase Authorized domains. For a
custom domain, set `PUBLIC_APP_URL` to the complete HTTPS origin in GitHub so
invitation URLs use that domain. With no variable, the workflow uses the
Cloud Run service URL discovered from GCP.

For the Hosting front, leave `PUBLIC_APP_URL` unchanged while reviewing this
PR. Before the release, set it manually to
`https://crown-and-borough.web.app` and trigger a new promotion so invitation
URLs returned by the backend use the memorable domain. The Cloud Run URL stays
available for diagnostics and rollback.

## GitHub Actions Automation Token

Create a repository secret named `RELEASE_PLEASE_TOKEN`. It is used by
release-please and by the automatic `main` to `develop` synchronization. A
fine-grained token for this repository needs `Contents: Read and write`,
`Pull requests: Read and write`, and `Issues: Read and write` permissions.

This token is intentional. A tag or pull request created with the default
`GITHUB_TOKEN` does not start subsequent workflows, which would prevent the
release tag from starting the deployment and would prevent the synchronization
pull request from running its checks. Do not use a Google service-account key
as a replacement.

```bash
gh secret set RELEASE_PLEASE_TOKEN --repo "$GITHUB_REPOSITORY"
```

The command reads the token without putting it in the repository. Rotate it
according to the repository's normal credential policy.

Create these repository labels before the first release workflow run:

```bash
gh label create "autorelease: pending" --repo "$GITHUB_REPOSITORY" --color "FBCA04"
gh label create "autorelease: tagged" --repo "$GITHUB_REPOSITORY" --color "5319E7"
```

## GitHub Actions Variables

Create repository **variables**, not secrets, for the values below. The
workflow has no service-account key secret and must not be given one.

| Variable                       | Value                                                     |
| ------------------------------ | --------------------------------------------------------- |
| `GCP_PROJECT_ID`               | `$PROJECT_ID`                                             |
| `GCP_REGION`                   | `$REGION`                                                 |
| `GCP_ARTIFACT_REGISTRY`        | `$REGION-docker.pkg.dev`                                  |
| `GCP_AR_REPOSITORY`            | `$AR_REPOSITORY`                                          |
| `GCP_CLOUD_RUN_SERVICE`        | `$CLOUD_RUN_SERVICE`                                      |
| `GCP_DEPLOYER_SERVICE_ACCOUNT` | `$DEPLOYER_SA`                                            |
| `GCP_RUNTIME_SERVICE_ACCOUNT`  | `$RUNTIME_SA`                                             |
| `GCP_WIF_PROVIDER`             | `$WIF_PROVIDER`                                           |
| `VITE_FIREBASE_API_KEY`        | Firebase Web `apiKey`                                     |
| `VITE_FIREBASE_AUTH_DOMAIN`    | Firebase Web `authDomain`                                 |
| `VITE_FIREBASE_PROJECT_ID`     | Firebase Web `projectId`                                  |
| `VITE_FIREBASE_APP_ID`         | Firebase Web `appId`                                      |
| `PUBLIC_APP_URL`               | Optional complete HTTPS origin, usually the Cloud Run URL |
| `VITE_DISCORD_INVITE_URL`      | Optional HTTPS Discord invitation; no icon when empty     |
| `PUBLIC_HOSTING_URL`           | `https://crown-and-borough.web.app`                       |
| `BUG_APP_ID`                   | Optional GitHub App ID of the bug reporter                |
| `BUG_APP_INSTALLATION_ID`      | Optional installation ID of that App on this repository   |
| `GCP_BUG_APP_KEY_SECRET`       | Optional Secret Manager secret holding the App private key |
| `SMTP_HOST`                    | Optional SMTP server of the email notifications            |
| `SMTP_PORT`                    | Optional port, `587` (STARTTLS) by default, `465` for implicit TLS |
| `SMTP_TLS`                     | Optional `starttls` or `implicit`, when the port does not tell     |
| `SMTP_USERNAME`                | Optional SMTP account                                     |
| `SMTP_FROM`                    | Optional sender, `noreply@example.org` or `Name <noreply@example.org>` |
| `GCP_SMTP_PASSWORD_SECRET`     | Optional Secret Manager secret holding the SMTP password   |

With GitHub CLI, the variables can be set without writing any credential file:

```bash
gh variable set GCP_PROJECT_ID --repo "$GITHUB_REPOSITORY" --body "$PROJECT_ID"
gh variable set GCP_REGION --repo "$GITHUB_REPOSITORY" --body "$REGION"
gh variable set GCP_ARTIFACT_REGISTRY --repo "$GITHUB_REPOSITORY" --body "$REGION-docker.pkg.dev"
gh variable set GCP_AR_REPOSITORY --repo "$GITHUB_REPOSITORY" --body "$AR_REPOSITORY"
gh variable set GCP_CLOUD_RUN_SERVICE --repo "$GITHUB_REPOSITORY" --body "$CLOUD_RUN_SERVICE"
gh variable set GCP_DEPLOYER_SERVICE_ACCOUNT --repo "$GITHUB_REPOSITORY" --body "$DEPLOYER_SA"
gh variable set GCP_RUNTIME_SERVICE_ACCOUNT --repo "$GITHUB_REPOSITORY" --body "$RUNTIME_SA"
gh variable set GCP_WIF_PROVIDER --repo "$GITHUB_REPOSITORY" --body "$WIF_PROVIDER"

# Set these four from the Firebase Web app configuration.
gh variable set VITE_FIREBASE_API_KEY --repo "$GITHUB_REPOSITORY" --body "replace-me"
gh variable set VITE_FIREBASE_AUTH_DOMAIN --repo "$GITHUB_REPOSITORY" --body "replace-me"
gh variable set VITE_FIREBASE_PROJECT_ID --repo "$GITHUB_REPOSITORY" --body "$PROJECT_ID"
gh variable set VITE_FIREBASE_APP_ID --repo "$GITHUB_REPOSITORY" --body "replace-me"

# Optional when invitation links should use a custom origin.
gh variable set PUBLIC_APP_URL --repo "$GITHUB_REPOSITORY" --body "$PUBLIC_APP_URL"
gh variable set PUBLIC_HOSTING_URL --repo "$GITHUB_REPOSITORY" --body "https://crown-and-borough.web.app"
```

### Bug report token

The player's game view attached to a report is stored in the Firestore
collection `bugReports` (backend-only, denied to clients by `firestore.rules`),
never on GitHub: the document has a readable ID ending in the issue's
number (`partie-du-mardi-t12-heloise-issue-42` for issue #42) and its
`issueUrl` field links back to the issue. The report is deleted when the issue
is closed (see the webhook below); it can also be deleted from the console at
any time.

The in-game bug report dialog files public issues through `POST /api/bugs`,
as a GitHub App installed on this repository with the single permission
*Issues: read and write*. The server signs a short-lived JWT with the App
private key and exchanges it for a one-hour installation token. The private
key is a secret: keep it in Secret Manager, never in a repository variable or
file. The App ID and installation ID are not secret.

```bash
# Store the downloaded private key, grant the runtime access, then delete the file.
gcloud secrets create github-bug-app-key --project "$PROJECT_ID" --data-file=PATH/TO/KEY.pem
gcloud secrets add-iam-policy-binding github-bug-app-key --project "$PROJECT_ID" \
  --member "serviceAccount:$RUNTIME_SA" --role roles/secretmanager.secretAccessor
shred -u PATH/TO/KEY.pem

gh variable set GCP_BUG_APP_KEY_SECRET --repo "$GITHUB_REPOSITORY" --body github-bug-app-key
gh variable set BUG_APP_ID --repo "$GITHUB_REPOSITORY" --body "$BUG_APP_ID"
gh variable set BUG_APP_INSTALLATION_ID --repo "$GITHUB_REPOSITORY" --body "$BUG_APP_INSTALLATION_ID"
```

The deployment mounts the key as `GITHUB_BUG_APP_PRIVATE_KEY` and passes the two
identifiers as `GITHUB_BUG_APP_ID` and `GITHUB_BUG_APP_INSTALLATION_ID`. When
any of the three variables is empty nothing is set, `GET /api/bugs` reports
`{"enabled": false}` and the dialog greys out "Send" (the "Fill in on GitHub"
path keeps working). Rotate the key by generating a new one on the App page and
adding a version of the secret (`gcloud secrets versions add`), then redeploy.
Locally, set the three `GITHUB_BUG_APP_*` variables, or `GITHUB_BUG_TOKEN` with
a personal fine-grained token, in the shell that starts the server.

#### Purge of the reports

Closing a bug issue deletes its private report (the `bugReports` document
whose `issueUrl` is the issue). GitHub tells the server through the App's
webhook, which `POST`s every issue event to `/api/github/webhook`; the server
checks the HMAC-SHA256 signature with a shared secret and only acts on `closed`
events of this repository. Without `GITHUB_BUG_WEBHOOK_SECRET` the route does
not exist and reports are kept.

```bash
# A random shared secret, kept in Secret Manager like the private key.
openssl rand -hex 32 | gcloud secrets create github-bug-webhook-secret --project "$PROJECT_ID" --data-file=-
gcloud secrets add-iam-policy-binding github-bug-webhook-secret --project "$PROJECT_ID" \
  --member "serviceAccount:$RUNTIME_SA" --role roles/secretmanager.secretAccessor
gh variable set GCP_BUG_WEBHOOK_SECRET --repo "$GITHUB_REPOSITORY" --body github-bug-webhook-secret
```

Then, in the GitHub App settings: turn **Active** on under *Webhook*, set the
URL to `https://<application domain>/api/github/webhook`, paste the same secret
(`gcloud secrets versions access latest --secret github-bug-webhook-secret`),
and under *Subscribe to events* tick **Issues** (this needs no extra
permission: *Issues: read and write* already covers it). The delivery history
of the App shows each call; a failed one can be redelivered.

### Email notifications

Players can opt in to emails for a new turn and for chat messages (profile
page). The server sends them through any SMTP server, with the Go standard
library only. The connection is always encrypted: STARTTLS on port 587 (the
default) or implicit TLS on port 465; a server offering neither is refused. For
an implicit TLS port other than 465, set `SMTP_TLS` to `implicit`.

| Variable                   | Role                                                        |
| -------------------------- | ----------------------------------------------------------- |
| `SMTP_HOST`                | Server host name; empty disables sending                    |
| `SMTP_PORT`                | `587` by default, `465` for implicit TLS                    |
| `SMTP_TLS`                 | `starttls` or `implicit`; empty follows the port            |
| `SMTP_USERNAME`            | Account; empty means no authentication                      |
| `SMTP_PASSWORD`            | Password, from Secret Manager in the deployment             |
| `SMTP_FROM`                | Sender address; empty disables sending                      |

The links in the emails start with `PUBLIC_APP_URL`. The password is a secret:
keep it in Secret Manager, never in a repository variable.

```bash
printf '%s' "$SMTP_PASSWORD" | gcloud secrets create smtp-password --project "$PROJECT_ID" --data-file=-
gcloud secrets add-iam-policy-binding smtp-password --project "$PROJECT_ID" \
  --member "serviceAccount:$RUNTIME_SA" --role roles/secretmanager.secretAccessor

gh variable set GCP_SMTP_PASSWORD_SECRET --repo "$GITHUB_REPOSITORY" --body smtp-password
gh variable set SMTP_HOST --repo "$GITHUB_REPOSITORY" --body "$SMTP_HOST"
gh variable set SMTP_USERNAME --repo "$GITHUB_REPOSITORY" --body "$SMTP_USERNAME"
gh variable set SMTP_FROM --repo "$GITHUB_REPOSITORY" --body "$SMTP_FROM"
```

A username needs a password: the workflow stops when `SMTP_USERNAME` is set
without `GCP_SMTP_PASSWORD_SECRET`, and the server refuses to start with a
username and an empty password. A newline at the end of the secret is ignored.

The deployment passes `SMTP_HOST`, `SMTP_FROM`, `SMTP_PORT`, `SMTP_TLS` and
`SMTP_USERNAME`, and mounts the secret as `SMTP_PASSWORD`. The secrets mounted
on the service are exactly those the workflow configures: one that is no longer
configured is unmounted at the next deployment. When `SMTP_HOST` or
`SMTP_FROM` is empty nothing is set, the deployment works unchanged and the
server logs one line per skipped email, without address or content. The emails
are sent before the request handler returns, because Cloud Run throttles the
CPU of work left running after the response. Locally, export the `SMTP_*`
variables in the shell that runs `docker compose up`; hotseat and
`ONLINE_DEV_MODE` never send emails.

Replace every `replace-me` value before starting a deployment. Check the final
names, without printing their values, with:

```bash
gh variable list --repo "$GITHUB_REPOSITORY"
```

## First Promotion

After the workflow, release-please configuration, and variables are available
on `main`, merge the first release-please pull request. release-please creates
the SemVer tag and GitHub release with release notes. The tag automatically
starts the deployment workflow:

```bash
gh pr list --repo "$GITHUB_REPOSITORY" --label "autorelease: pending"
gh run list --repo "$GITHUB_REPOSITORY" --workflow deploy-cloudrun.yml
gh run watch --repo "$GITHUB_REPOSITORY"
```

The workflow builds and pushes the SHA-tagged image, deploys rules and indexes,
smoke-tests the candidate URL, and promotes the exact digest. It then deploys
Firebase Hosting and smoke-tests `PUBLIC_HOSTING_URL`. On the first Cloud Run
deployment, if `PUBLIC_APP_URL` is empty and the service has no URL yet, the
workflow briefly uses an internal placeholder to create the service, reads the
real `run.app` URL, and creates a second first-service revision with the real
origin before running the smoke test. That first-service revision necessarily
serves normal traffic; subsequent promotions use the isolated `smoke` tag.

There is no manual deployment trigger. To deploy a previous commit again, make
the desired release explicit through the release process rather than pushing a
second tag with an existing name. Only a successful candidate smoke test
followed by the promotion job changes service traffic.

## Manual Acceptance Checklist

Complete this checklist against `https://crown-and-borough.web.app` after the
Hosting deployment. Use two separate browser profiles or two browsers so
Firebase sessions cannot be confused.

1. Open the Hosting URL and confirm the application loads without Vite.
2. Sign in as Alice and Bob with separate email links, opening each link in the
   browser that requested it.
3. Complete both profiles and confirm that an unauthenticated request receives
   `401` while a signed-in request reaches `/api/auth/me`.
4. Create two games, join one through its invitation URL, and confirm each
   account sees only its own memberships and permitted projections.
5. Submit a turn from both accounts and verify public status and private state
   changes arrive through the Firestore `onSnapshot` listeners.
6. Check the report, winter flow, forced resolution, and a mobile-width view.
7. Reload both browsers and confirm Firebase sessions and memberships persist.
8. Allow the Cloud Run instance to scale to zero, reload the game, and verify
   that Firestore restores the games, pending submissions, reports, and private
   projections. A later candidate deployment can also be used to exercise a
   fresh instance.
9. Confirm that two games can progress in parallel without a projection or
   invitation from one game appearing in the other.
10. Inspect Cloud Run and Firebase logs for failures without recording ID
    tokens, complete email addresses, invitation codes, or private game data.

The emulator tests remain the safe place to validate rules, transactions, Auth
identities, leases, and concurrent mutations before changing a real project:

```bash
FIRESTORE_EMULATOR_HOST=127.0.0.1:8081 make test-firestore
```

## Smoke And Security Contract

The post-deployment smoke job verifies all of the following on the candidate
tag URL:

- `/healthz/ready` reports `{"status":"ready"}`;
- `/` and a client-side route return the embedded SPA root;
- `/api/rules` is reachable;
- `/api/games` and `/api/auth/me` return `401` without a Firebase token;
- `/`, a client route and `/api/version` carry the security headers
  (`X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`,
  `X-Frame-Options`, `Strict-Transport-Security` and
  `Content-Security-Policy`); only header names appear in the CI logs.

The Go server sets them for every response it serves, errors and CORS
preflights included, and `firebase.json` sets the same ones for Hosting. A unit
test fails if the two copies differ. The Content Security Policy is enforced and
only allows the application itself, Firebase (Auth and Firestore) and the
public GitHub release API. Outside production (`ONLINE_DEV_MODE` or a Firebase
emulator host in the environment) the Go server omits HSTS and also allows the
emulators on `localhost` and `127.0.0.1`.

The Firebase Auth helper pages under `/__/auth/` are served by Firebase from
its reserved namespace, which ignores the `headers` of `firebase.json`.

The Hosting smoke job performs the same checks against
`PUBLIC_HOSTING_URL`, proving that the static frontend, Cloud Run rewrites, and
authentication boundary work through the memorable public origin.

The local container smoke test still checks `/healthz`. On the public Cloud Run
hostname, the exact `/healthz` path is intercepted by the Cloud Run edge and
returns its own 404 before reaching the container, so the hosted smoke test
uses `/healthz/ready`, which verifies both the process and Firebase/Firestore
readiness.

The image verification step pulls the pushed digest and rejects credential-like
files and Admin/private-key environment variables. The final scratch image is
expected to contain only the Go binary, public game assets, and CA certificates.
Firebase Web configuration is public build configuration; Admin credentials are
provided to the Go SDK through Cloud Run Application Default Credentials.

## Vulnerability Scanning And Dependency Updates

Trivy scans the built container image twice, independently of source-level
`go.mod`/`package-lock.json` review:

- in `ci.yml`, against the image built from the pull request's sources, so a
  vulnerable dependency fails CI before merge;
- in `deploy-cloudrun.yml`, against the exact digest-pinned image that
  `build-and-push` just pushed to Artifact Registry, before `deploy-cloudrun`
  is allowed to run. This catches vulnerabilities disclosed between merge and
  release tag, and scans the artifact that is actually promoted rather than a
  freshly rebuilt approximation of it.

Policy: any `CRITICAL` or `HIGH` severity finding with an available fix fails
the workflow (`ignore-unfixed: true`, `exit-code: 1`). Findings without a
published fix do not block the build, since failing on them would only be
actionable by pinning to an unreleased patch; they remain visible in the
Trivy output. There is no `.trivyignore` in the repository; an exception
needs a comment explaining why the finding does not apply here.

Dependabot (`.github/dependabot.yml`) opens weekly version-update pull
requests for the four ecosystems the image depends on: `gomod` (root),
`npm` (`web/`), `github-actions` (root, grouped into one pull request), and
`docker` (the `Dockerfile`'s `node:22-alpine` and `golang:1.26-alpine` base
images). Each pull request runs the full CI suite, including the Trivy scan
above, before it can be merged. A base image bump is still worth a manual
look at the final `scratch` stage: only the Go binary, `assets`, and the CA
bundle are copied out of the `build` stage (see `Dockerfile`), so most base
image changes only affect build-time tooling, not what ships.

Dependabot version updates are separate from GitHub's Dependabot alerts and
security updates, which are a repository setting (Settings → Code security)
rather than a file in this repository; both must stay enabled for the
`gomod` and `npm` ecosystems to get expedited security-only pull requests
alongside the weekly version updates configured here.

## Costs, Quotas, And Logs

The free tier is a cost objective, not a guarantee. Billing can be affected by
region, Firestore listener reads, transaction retries, projection writes,
Firestore storage, Cloud Run requests and CPU, Artifact Registry storage, and
Cloud Logging retention.

Create a budget in **Billing > Budgets & alerts** for the selected billing
account and project. A useful first setup has alerts at 50%, 80%, and 100% of a
small monthly budget. Review these metrics at least weekly:

- Firestore document reads, writes, deletes, storage, and listener activity;
- Firebase Authentication email-link usage and sign-in quotas;
- Cloud Run request count, instance count, CPU, memory, and egress;
- Artifact Registry storage and image retention;
- Cloud Logging ingestion and retention.

Use structured error searches and short retention for development logs. Never
log Authorization headers, Firebase ID tokens, complete invitation codes,
complete email addresses, or unfiltered game state. Keep `max-instances=1` as a
cost limit only; it is not a consistency mechanism.

## Rollback

List recent revisions and identify the last known-good revision:

```bash
gcloud run revisions list \
  --service="$CLOUD_RUN_SERVICE" \
  --region="$REGION" \
  --project="$PROJECT_ID" \
  --sort-by='~metadata.creationTimestamp' \
  --limit=5
```

Route all traffic to the known-good revision after confirming it is healthy:

```bash
export PREVIOUS_REVISION="replace-with-known-good-revision"
gcloud run services update-traffic "$CLOUD_RUN_SERVICE" \
  --to-revisions="$PREVIOUS_REVISION=100" \
  --region="$REGION" \
  --project="$PROJECT_ID"
```

Rules and indexes are versioned in Git. To roll those back, restore the desired
repository revision and run a new controlled promotion; do not edit the live
rules only in the Firebase console.

## HTTP timeouts and rate limit

The server sets explicit timeouts (headers 10 s, request 30 s, response 60 s,
idle 120 s) so slow clients cannot hold a Cloud Run concurrency slot.

An in-memory token bucket per client address limits four classes of request,
each with its own bucket: `/api/auth/*`, the routes that take an invitation
code (see below), the order preview and victory simulation routes, and every
other non-read `/api/*` request (game creation,
join, orders, resolution, chat posts, bug reports). Reads, health checks and
static files are not limited. Excess requests get `429` with `Retry-After`.
The limit is per instance, and `scripts/league-server.sh` disables it because
every agent of a league calls from the same address.

Invitation codes (`POST /api/games/{id}/join` and any request carrying an
`inviteCode` query parameter, `GET` included: `join-preview`,
`seed-candidates/{index}/map`) draw from a dedicated bucket capped at 20
attempts per window, whatever `RATE_LIMIT_REQUESTS` says, because a code
carries about 30 bits of entropy and is only safe while guesses are bounded.

| Variable              | Default | Meaning                                             |
|-----------------------|---------|-----------------------------------------------------|
| `RATE_LIMIT_REQUESTS` | `120`   | Burst size and requests refilled per window; `0` disables |
| `RATE_LIMIT_WINDOW`   | `1m`    | Go duration of the refill window                    |
| `TRUSTED_PROXY_HOPS`  | `1` on Cloud Run (`K_SERVICE` set), else `0` | Proxies appending to `X-Forwarded-For` |

The effective values are logged at startup; an invalid value is reported and
ignored.

`X-Forwarded-For` is client controlled: only the entry added by the trusted
proxies (the one `TRUSTED_PROXY_HOPS` from the right) is used, otherwise the
peer address. IPv6 clients are keyed by their `/64` network.

The default of `1` fits a request that reaches the Cloud Run URL directly. The
Firebase Hosting rewrite is a second proxy: check the `X-Forwarded-For` chain
that Cloud Run receives through `PUBLIC_HOSTING_URL`, and raise
`TRUSTED_PROXY_HOPS` to `2` if its last entry is a Hosting address rather than
the player. Otherwise every player behind that address shares one bucket.

## Invitation codes: lifetime, replay and revocation

- A code has 6 characters out of 32 (about 30 bits). Only its SHA-256 hash is
  stored (`invitations/{hash}`); the clear code is shown to the game creator
  only and is never logged.
- A code has no expiry. It is valid until the invitation is disabled
  (`Active: false`). An admin revokes the codes of a game from the admin
  screen (`/admin`, "Disable the invitation code") or with
  `POST /api/admin/games/{id}/disable-invitation` (preview by default, send
  `"dryRun": false` to apply); no need to compute the hash. See "Admin claim".
- A code is not single-use: it is shared with every house of the game. A member
  presenting it again gets the idempotent answer (`joined: false`); once the
  game is full a new joiner gets `409 game_full`.
- A code only opens its own game. Unknown, malformed, disabled and foreign
  codes all answer `403 invalid_invitation` with the same body, so the response
  does not reveal whether a code exists.
- Guesses are bounded by the invitation rate limit above (`429` beyond it).

## Admin claim

The admin interface (`/admin`, `POST /api/admin/games/{id}/add-troops`,
`add-mill`, `add-resources`, `disable-invitation`) is reserved to accounts whose Firebase Auth
custom claim `admin` is `true`. It is granted by hand, like `game_creator`, and
only takes effect once the account's ID token is renewed (sign out and in, or
wait up to an hour). Grant it with the helper used for `game_creator`, passing `--claim admin`
(`grant` by default, `revoke` to remove it; the other claims are preserved):

```bash
cd scripts/grant-game-creator
npm install
gcloud auth application-default login
export FIREBASE_PROJECT_ID="$PROJECT_ID"
npm run grant -- admin@example.com grant --claim admin
```

The account must have completed an email-link sign-in once (it must appear in
Firebase Console > Authentication > Users). Anyone else gets `404` on the admin routes and sees no admin link.

Every applied repair leaves a document in `games/{id}/adminLog` (who, when,
action, parameters, diff); clients cannot read it. Review the accounts holding
`admin` as often as those holding `game_creator`.
