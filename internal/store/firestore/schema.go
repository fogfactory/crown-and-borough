package firestorestore

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	cloudfirestore "cloud.google.com/go/firestore"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/rhythm"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// Duration and score fields are additive and have defaults when absent, so the
// existing document version remains readable without a destructive migration.
const schemaVersion = 1

type playerDocument struct {
	ID      models.PlayerID `firestore:"id"`
	Name    string          `firestore:"name"`
	Color   string          `firestore:"color,omitempty"`
	ActorID string          `firestore:"actorId,omitempty"`
	// AccountName is never written in an incognito game.
	AccountName string `firestore:"accountName,omitempty"`
	NameLocked  bool   `firestore:"nameLocked,omitempty"`
}

type gameDocument struct {
	SchemaVersion int          `firestore:"schemaVersion"`
	ID            store.GameID `firestore:"id"`
	Name          string       `firestore:"name"`
	Seed          string       `firestore:"seed"`
	OwnerUID      string       `firestore:"ownerUid"`
	MemberUIDs    []string     `firestore:"memberUids"`
	SpectatorUID  string       `firestore:"spectatorUid,omitempty"`
	Incognito     bool         `firestore:"incognito,omitempty"`
	// Phase is store.PhaseLobby until the last slot is taken: the game has no
	// canonical document, view or map yet.
	Phase store.Phase `firestore:"phase"`
	// FixedSeed is the seed the creator imposed on a lobby (no vote).
	FixedSeed string `firestore:"fixedSeed,omitempty"`
	// AwaitingCreator: the creator, seated from the creation, has not confirmed
	// their house name and vote yet (see store.GameSnapshot.AwaitingCreator).
	AwaitingCreator bool `firestore:"awaitingCreator,omitempty"`
	// HouseNames are the house names members entered in the lobby, by member
	// uid, so that their uniqueness is checked on this document alone. They
	// become public with the houses when the game starts, and are dropped then.
	HouseNames map[string]string `firestore:"houseNames,omitempty"`
	Players    []playerDocument  `firestore:"players"`
	Status     store.Status      `firestore:"status"`
	// The calendar position (see setCalendar), zero until the game starts. The
	// turn phase has its own key: `phase` is the lifecycle phase above.
	Turn          int                              `firestore:"turn"`
	CalendarTurn  int                              `firestore:"calendarTurn"`
	Year          int                              `firestore:"year"`
	Season        models.Season                    `firestore:"season"`
	TurnPhase     models.TurnPhase                 `firestore:"turnPhase"`
	YearCount     int                              `firestore:"yearCount"`
	Scores        map[string]engine.ScoreBreakdown `firestore:"scores"`
	WinnerUID     string                           `firestore:"winnerUid,omitempty"`
	SubmittedUIDs []string                         `firestore:"submittedUids"`
	// ReportHeaders are the calendar positions of the reports of the game, in
	// the order they were written (the report of index i is the i-th entry;
	// its document is keyed by the entry's turn). They sit here, appended by
	// the resolution transaction, so that the report list and the range check
	// of a report cost the one read of this document, whatever the number of
	// reports.
	ReportHeaders []models.CalendarPosition `firestore:"reportHeaders,omitempty"`
	// DraftUIDs are the members holding an unsealed draft this turn: the
	// status is public, the content (in the submission documents) is not.
	DraftUIDs    []string `firestore:"draftUids,omitempty"`
	RequiredUIDs []string `firestore:"requiredUids"`
	// Rhythm is the optional pace of the game and DeadlineAt when the current
	// turn resolves by itself (UTC); both are on the document the front
	// listens to. DeadlineAt is absent without a rhythm, in a lobby and once
	// the game is over, which is what keeps it out of the due-games query.
	// StartedAt anchors the daily slots of the rhythm.
	Rhythm     *rhythm.Rhythm `firestore:"rhythm,omitempty"`
	DeadlineAt *time.Time     `firestore:"deadlineAt,omitempty"`
	StartedAt  *time.Time     `firestore:"startedAt,omitempty"`
	Revision   int64          `firestore:"revision"`
	CreatedAt  time.Time      `firestore:"createdAt"`
	UpdatedAt  time.Time      `firestore:"updatedAt"`
}

// lobbyDocument holds a member's seed ranking and arms preferences in the lobby
// of games/{id}. It sits in a collection of its own, readable by the backend
// only, because the game document is readable by every member and a vote or a
// preference must stay private.
type lobbyDocument struct {
	SchemaVersion int    `firestore:"schemaVersion"`
	UID           string `firestore:"uid"`
	SeedRanking   []int  `firestore:"seedRanking"`
	// Arms are the arms preferences, one nested value rewritten as a whole.
	Arms store.ArmsPreferences `firestore:"arms"`
}

// lobbyEntry is the private lobby entry the document holds.
func (d lobbyDocument) lobbyEntry() store.LobbyEntry {
	return store.LobbyEntry{SeedRanking: d.SeedRanking, Arms: d.Arms}
}

type canonicalDocument struct {
	SchemaVersion int                    `firestore:"schemaVersion"`
	ID            store.GameID           `firestore:"id"`
	Seed          string                 `firestore:"seed"`
	Turn          int                    `firestore:"turn"`
	Revision      int64                  `firestore:"revision"`
	State         map[string]interface{} `firestore:"state"`
	MapJSON       string                 `firestore:"mapJson"`
	SubmittedUIDs []string               `firestore:"submittedUids"`
	Resolution    *resolutionClaim       `firestore:"resolution,omitempty"`
	UpdatedAt     time.Time              `firestore:"updatedAt"`
}

type resolutionClaim struct {
	OperationID  string    `firestore:"operationId"`
	ClaimedAt    time.Time `firestore:"claimedAt"`
	LeaseUntil   time.Time `firestore:"leaseUntil"`
	BaseRevision int64     `firestore:"baseRevision"`
	Turn         int       `firestore:"turn"`
}

type submissionDocument struct {
	SchemaVersion int    `firestore:"schemaVersion"`
	UID           string `firestore:"uid"`
	PlayerID      string `firestore:"playerId"`
	Turn          int    `firestore:"turn"`
	OrdersJSON    string `firestore:"ordersJson"`
	// Status is store.OrdersDraft for an unsealed draft; empty means sealed
	// orders (documents written before drafts existed).
	Status      store.OrdersStatus `firestore:"status,omitempty"`
	SubmittedAt time.Time          `firestore:"submittedAt"`
}

type reportDocument struct {
	SchemaVersion int                    `firestore:"schemaVersion"`
	GameID        store.GameID           `firestore:"gameId"`
	Turn          int                    `firestore:"turn"`
	Report        map[string]interface{} `firestore:"report"`
	Privacy       map[string]interface{} `firestore:"privacy,omitempty"`
	CreatedAt     time.Time              `firestore:"createdAt"`
}

type viewDocument struct {
	SchemaVersion int                    `firestore:"schemaVersion"`
	GameID        store.GameID           `firestore:"gameId"`
	UID           string                 `firestore:"uid"`
	Revision      int64                  `firestore:"revision"`
	Turn          int                    `firestore:"turn"`
	Season        models.Season          `firestore:"season"`
	State         map[string]interface{} `firestore:"state"`
	UpdatedAt     time.Time              `firestore:"updatedAt"`
}

// observerDocument is a full-visibility projection for a creator who chose
// not to occupy a player slot. Reports remain available through the REST API;
// the document only points at the latest report to keep realtime writes small.
type observerDocument struct {
	SchemaVersion        int                    `firestore:"schemaVersion"`
	GameID               store.GameID           `firestore:"gameId"`
	UID                  string                 `firestore:"uid"`
	Revision             int64                  `firestore:"revision"`
	Turn                 int                    `firestore:"turn"`
	Season               models.Season          `firestore:"season"`
	State                map[string]interface{} `firestore:"state"`
	LatestReportTurn     int                    `firestore:"latestReportTurn,omitempty"`
	LatestReportRevision int64                  `firestore:"latestReportRevision,omitempty"`
	UpdatedAt            time.Time              `firestore:"updatedAt"`
}

type filteredReportDocument struct {
	SchemaVersion int                    `firestore:"schemaVersion"`
	GameID        store.GameID           `firestore:"gameId"`
	UID           string                 `firestore:"uid"`
	Revision      int64                  `firestore:"revision"`
	Turn          int                    `firestore:"turn"`
	Season        models.Season          `firestore:"season"`
	Report        map[string]interface{} `firestore:"report"`
	UpdatedAt     time.Time              `firestore:"updatedAt"`
}

type profileDocument struct {
	SchemaVersion int       `firestore:"schemaVersion"`
	UID           string    `firestore:"uid"`
	Email         string    `firestore:"email"`
	DisplayName   string    `firestore:"displayName"`
	CreatedAt     time.Time `firestore:"createdAt"`
	UpdatedAt     time.Time `firestore:"updatedAt"`

	LastSeenVersion  string `firestore:"lastSeenVersion"`
	HideReleaseNotes bool   `firestore:"hideReleaseNotes"`

	// Notifications is absent from documents written before the email
	// notifications existed: it decodes to all-off settings.
	Notifications notificationsDocument `firestore:"notifications"`
}

type notificationsDocument struct {
	NewTurn          bool   `firestore:"newTurn"`
	PrivateMessage   bool   `firestore:"privateMessage"`
	PublicMessage    bool   `firestore:"publicMessage"`
	ReduceWhenActive bool   `firestore:"reduceWhenActive"`
	Language         string `firestore:"language"`
}

type invitationDocument struct {
	SchemaVersion int          `firestore:"schemaVersion"`
	GameID        store.GameID `firestore:"gameId"`
	CreatedBy     string       `firestore:"createdBy"`
	CodeHash      string       `firestore:"codeHash"`
	CreatedAt     time.Time    `firestore:"createdAt"`
	Active        bool         `firestore:"active"`
}

func gameRef(client *cloudfirestore.Client, id store.GameID) *cloudfirestore.DocumentRef {
	return client.Collection("games").Doc(string(id))
}

func lobbyCollection(client *cloudfirestore.Client, id store.GameID) *cloudfirestore.CollectionRef {
	return gameRef(client, id).Collection("lobby")
}

func lobbyRef(client *cloudfirestore.Client, id store.GameID, uid string) *cloudfirestore.DocumentRef {
	return lobbyCollection(client, id).Doc(uid)
}

func canonicalRef(client *cloudfirestore.Client, id store.GameID) *cloudfirestore.DocumentRef {
	return gameRef(client, id).Collection("canonical").Doc("current")
}

func submissionCollection(client *cloudfirestore.Client, id store.GameID, turn int) *cloudfirestore.CollectionRef {
	return gameRef(client, id).Collection("turns").Doc(strconv.Itoa(turn)).Collection("submissions")
}

func reportCollection(client *cloudfirestore.Client, id store.GameID) *cloudfirestore.CollectionRef {
	return gameRef(client, id).Collection("reports")
}

func viewRef(client *cloudfirestore.Client, id store.GameID, uid string) *cloudfirestore.DocumentRef {
	return gameRef(client, id).Collection("views").Doc(uid)
}

func observerRef(client *cloudfirestore.Client, id store.GameID, uid string) *cloudfirestore.DocumentRef {
	return gameRef(client, id).Collection("observer").Doc(uid)
}

func filteredReportRef(client *cloudfirestore.Client, id store.GameID, uid string, turn int) *cloudfirestore.DocumentRef {
	return gameRef(client, id).Collection("reports").Doc(uid).Collection("turns").Doc(strconv.Itoa(turn))
}

func invitationRef(client *cloudfirestore.Client, codeHash string) *cloudfirestore.DocumentRef {
	return client.Collection("invitations").Doc(strings.ToLower(strings.TrimSpace(codeHash)))
}

func jsonMap(value interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if result == nil {
		result = make(map[string]interface{})
	}
	if path := nestedArrayPath(result); path != "" {
		return nil, fmt.Errorf("firestore cannot store the nested array at %s", strings.TrimPrefix(path, "."))
	}
	return result, nil
}

// nestedArrayPath returns the path of an array held directly by another
// array, or "" when there is none. Firestore rejects such documents, and
// inside a transaction the rejection surfaces only as a lock timeout, so the
// encoder fails first. The path is only built on the way back up: a document
// without nested arrays costs one walk and no allocation.
func nestedArrayPath(value interface{}) string {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, item := range typed {
			if path := nestedArrayPath(item); path != "" {
				return "." + key + path
			}
		}
	case []interface{}:
		for index, item := range typed {
			if _, isArray := item.([]interface{}); isArray {
				return fmt.Sprintf("[%d]", index)
			}
			if path := nestedArrayPath(item); path != "" {
				return fmt.Sprintf("[%d]%s", index, path)
			}
		}
	}
	return ""
}

func decodeJSONMap(source map[string]interface{}, target interface{}) error {
	data, err := json.Marshal(source)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func jsonString(value interface{}) (string, error) {
	data, err := json.Marshal(value)
	return string(data), err
}

func decodeJSONString(source string, target interface{}) error {
	return json.Unmarshal([]byte(source), target)
}

func ordersJSON(input engine.OrdersInput) (string, error) {
	data, err := json.Marshal(input)
	return string(data), err
}

func decodeOrdersJSON(value string) (engine.OrdersInput, error) {
	var input engine.OrdersInput
	if err := json.Unmarshal([]byte(value), &input); err != nil {
		return engine.OrdersInput{}, err
	}
	return input, nil
}

func decodeGameDocument(snapshot *cloudfirestore.DocumentSnapshot) (gameDocument, error) {
	var document gameDocument
	if err := snapshot.DataTo(&document); err != nil {
		return gameDocument{}, fmt.Errorf("decode game %q: %w", snapshot.Ref.ID, err)
	}
	if document.SchemaVersion != schemaVersion {
		return gameDocument{}, fmt.Errorf("%w: games/%s has version %d, want %d", ErrSchemaVersion, snapshot.Ref.ID, document.SchemaVersion, schemaVersion)
	}
	return document, nil
}

func decodeCanonicalDocument(snapshot *cloudfirestore.DocumentSnapshot) (canonicalDocument, error) {
	var document canonicalDocument
	if err := snapshot.DataTo(&document); err != nil {
		return canonicalDocument{}, fmt.Errorf("decode canonical document: %w", err)
	}
	if document.SchemaVersion != schemaVersion {
		return canonicalDocument{}, fmt.Errorf("%w: canonical has version %d, want %d", ErrSchemaVersion, document.SchemaVersion, schemaVersion)
	}
	return document, nil
}

func decodeSubmissionDocument(snapshot *cloudfirestore.DocumentSnapshot) (submissionDocument, error) {
	var document submissionDocument
	if err := snapshot.DataTo(&document); err != nil {
		return submissionDocument{}, fmt.Errorf("decode submission %q: %w", snapshot.Ref.Path, err)
	}
	if document.SchemaVersion != schemaVersion {
		return submissionDocument{}, fmt.Errorf("%w: submission %s has version %d, want %d", ErrSchemaVersion, snapshot.Ref.Path, document.SchemaVersion, schemaVersion)
	}
	return document, nil
}

func decodeReportDocument(snapshot *cloudfirestore.DocumentSnapshot) (reportDocument, error) {
	var document reportDocument
	if err := snapshot.DataTo(&document); err != nil {
		return reportDocument{}, fmt.Errorf("decode report %q: %w", snapshot.Ref.Path, err)
	}
	if document.SchemaVersion != schemaVersion {
		return reportDocument{}, fmt.Errorf("%w: report %s has version %d, want %d", ErrSchemaVersion, snapshot.Ref.Path, document.SchemaVersion, schemaVersion)
	}
	return document, nil
}

func decodeProfileDocument(snapshot *cloudfirestore.DocumentSnapshot) (profileDocument, error) {
	var document profileDocument
	if err := snapshot.DataTo(&document); err != nil {
		return profileDocument{}, fmt.Errorf("decode profile %q: %w", snapshot.Ref.ID, err)
	}
	if document.SchemaVersion != schemaVersion {
		return profileDocument{}, fmt.Errorf("%w: players/%s has version %d, want %d", ErrSchemaVersion, snapshot.Ref.ID, document.SchemaVersion, schemaVersion)
	}
	return document, nil
}

func decodeInvitationDocument(snapshot *cloudfirestore.DocumentSnapshot) (invitationDocument, error) {
	var document invitationDocument
	if err := snapshot.DataTo(&document); err != nil {
		return invitationDocument{}, fmt.Errorf("decode invitation %q: %w", snapshot.Ref.ID, err)
	}
	if document.SchemaVersion != schemaVersion {
		return invitationDocument{}, fmt.Errorf("%w: invitations/%s has version %d, want %d", ErrSchemaVersion, snapshot.Ref.ID, document.SchemaVersion, schemaVersion)
	}
	return document, nil
}

// dueAt reports whether the game is started, not over, and its turn deadline
// is at or before now: the one condition the due-games query and the claim of
// an automatic resolution both apply.
func (game gameDocument) dueAt(now time.Time) bool {
	return game.Phase != store.PhaseLobby && game.Status != store.StatusFinished &&
		store.DeadlinePassed(game.DeadlineAt, now)
}

// setCalendar records the calendar position of the game on the document.
func (d *gameDocument) setCalendar(position models.CalendarPosition) {
	d.Turn, d.CalendarTurn, d.Year, d.Season, d.TurnPhase = position.Turn, position.CalendarTurn, position.Year, position.Season, position.Phase
}
