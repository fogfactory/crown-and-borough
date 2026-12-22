package i18n

import (
	"net/http"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Language is one of the player-facing languages supported by the game.
type Language string

const (
	English Language = "en"
	French  Language = "fr"
)

// Message keeps a catalog key and its formatting arguments together. Engine
// errors retain this value so the API can render the same diagnostic in the
// language selected by the client.
type Message struct {
	Key  string
	Args []any
}

const (
	ErrorChainsInWinter    = "error.chains_in_winter"
	ErrorWinterOutOfSeason = "error.winter_out_of_season"
	ErrorUnknownPlayer     = "error.unknown_player"
	ErrorPlayerRequired    = "error.player_required"
	ErrorForeignChain      = "error.foreign_chain"
	ErrorForeignWinter     = "error.foreign_winter"
	ErrorNobleUnknown      = "error.unknown_noble"
	ErrorNobleMismatch     = "error.noble_mismatch"
	ErrorNobleNotOwned     = "error.noble_not_owned"
	ErrorDuplicateEmission = "error.duplicate_emission"
	ErrorSupportNoAttack   = "error.support_no_attack"

	// Candidacy turn (the call to candidacies inserted before a winter in
	// which an election is open).
	ErrorCandidacyTurnOnly       = "error.candidacy.turn_only"
	ErrorCandidacyOutOfTurn      = "error.candidacy.out_of_turn"
	ErrorCandidacyUnknownNoble   = "error.candidacy.unknown_noble"
	ErrorCandidacyNotEligible    = "error.candidacy.not_eligible"
	ErrorCandidacyElectionClosed = "error.candidacy.election_not_open"
	ErrorCandidacyAlreadyFiled   = "error.candidacy.already_filed"

	WarningChainReplaced         = "warning.chain_replaced"
	WarningStarvingAttack        = "warning.starving_attack"
	WarningStarvingSupport       = "warning.starving_support"
	WarningStarvingTransfer      = "warning.starving_transfer"
	WarningPillageNoInfra        = "warning.pillage_no_infrastructure"
	WarningPillageRuin           = "warning.pillage_ruin"
	WarningTransferDestination   = "warning.transfer_destination"
	WarningTransferOutOfRange    = "warning.transfer_out_of_range"
	WarningTransferInterceptable = "warning.transfer_interceptable"
	WarningManeuverNobles        = "warning.maneuver_nobles"
	WarningSimulationApprox      = "warning.simulation_approximate"
	WarningSupportAttacker       = "warning.support_attacker"
	WarningSupportNoAttack       = "warning.support_no_attack"
	WarningSupportOpposing       = "warning.support_opposing"
	WarningAttackOwnArmy         = "warning.attack_own_army"
	WarningRunningChainInapplied = "warning.running_chain_inapplicable"

	ParseNoHeader                    = "error.parse.no_header"
	ParseBadHeader                   = "error.parse.bad_header"
	ParseNobleNotFound               = "error.parse.noble_not_found"
	ParseOrderSymbolMissing          = "error.parse.order_symbol_missing"
	ParseUnclosedParenthesis         = "error.parse.unclosed_parenthesis"
	ParsePositionRequired            = "error.parse.position_required"
	ParsePositionOnlyOne             = "error.parse.position_only_one"
	ParseOrderPositionRequired       = "error.parse.order_position_required"
	ParseUnsupportedOrderSymbol      = "error.parse.unsupported_order_symbol"
	ParseDestinationRequired         = "error.parse.destination_required"
	ParseDestinationOnlyOne          = "error.parse.destination_only_one"
	ParseSupportPositionRequired     = "error.parse.support_position_required"
	ParseOffensiveSupportDestination = "error.parse.offensive_support_destination"
	ParseSupportShape                = "error.parse.support_shape"
	ParseOffensiveSupportDash        = "error.parse.offensive_support_dash"
	ParseManeuverDestinationRequired = "error.parse.maneuver_destination_required"
	ParseManeuverCount               = "error.parse.maneuver_count"
	ParseSacrificeStake              = "error.parse.sacrifice_stake"
	ParseAssignmentEmptyNoble        = "error.parse.assignment_empty_noble"
	ParseAssignmentInvalidNoble      = "error.parse.assignment_invalid_noble"
	ParseAssignmentUnknownNoble      = "error.parse.assignment_unknown_noble"
	ParseCodeFormat                  = "error.parse.code_format"
	ParseTerritoryUnknown            = "error.parse.territory_unknown"
	ParseTransferAmount              = "error.parse.transfer_amount"
	ParseTransferShape               = "error.parse.transfer_shape"

	WinterOrderShape             = "error.winter.order_shape"
	WinterOrderTargetOnlyOne     = "error.winter.target_only_one"
	WinterUnknownSymbol          = "error.winter.unknown_symbol"
	WinterTerritoryTrigramFormat = "error.winter.territory_code_format"
	WinterTerritoryUnknown       = "error.winter.territory_unknown"
	WinterNobleCodeFormat        = "error.winter.noble_code_format"
	WinterNobleUnknown           = "error.winter.noble_unknown"
	WinterUnknownSubtype         = "error.winter.unknown_subtype"
	WinterTransferShape          = "error.winter.transfer_shape"
	WinterTransferAmount         = "error.winter.transfer_amount"
	WinterFiefShape              = "error.winter.fief_shape"
	WinterFiefFoundShape         = "error.winter.fief_found_shape"
	WinterFiefAnnexShape         = "error.winter.fief_annex_shape"
	WinterFiefRankShape          = "error.winter.fief_rank_shape"
	WinterFiefAssignShape        = "error.winter.fief_assign_shape"
	WinterFiefRenounceClaimShape = "error.winter.fief_renounce_claim_shape"
	WinterFiefRenounceTitleShape = "error.winter.fief_renounce_title_shape"
	WinterRoyalShape             = "error.winter.royal_shape"
	WinterRoyalAnnexShape        = "error.winter.royal_annex_shape"
	WinterRoyalRankShape         = "error.winter.royal_rank_shape"
	WinterRoyalFoundShape        = "error.winter.royal_found_shape"
	WinterRoyalGrantShape        = "error.winter.royal_grant_shape"
	WinterMarriageShape          = "error.winter.marriage_shape"
	WinterTransferNobleShape     = "error.winter.transfer_noble_shape"
	WinterNobleDrawShape         = "error.winter.noble_draw_shape"
	WinterActionSeasonOnly       = "error.winter.action_season_only"
	WinterRecruitNobleShape      = "error.winter.recruit_noble_shape"
	WinterDignityShape           = "error.winter.dignity_shape"
	WinterCandidacyShape         = "error.winter.candidacy_shape"
	WinterVoteShape              = "error.winter.vote_shape"
	WinterExcommunicationShape   = "error.winter.excommunication_shape"
	WinterRitualShape            = "error.winter.ritual_shape"
	WinterBuyCardinalShape       = "error.winter.buy_cardinal_shape"
	WinterBuyCardinalBid         = "error.winter.buy_cardinal_bid"
	WinterInquiryShape           = "error.winter.inquiry_shape"
	WinterTrialShape             = "error.winter.trial_shape"
	WinterRitualDuplicateNoble   = "error.winter.ritual_duplicate_noble"
	WinterClaimShape             = "error.winter.claim_shape"
	WinterDiscardNobleShape      = "error.winter.discard_noble_shape"
	WinterMillMaxLevelReached    = "mill_max_level_reached"
	DeckOrderShape               = "error.special.order_shape"
	DeckOrderKindUnknown         = "error.special.kind_unknown"
	DeckOrderKindNotPlayable     = "error.special.kind_not_playable"
	DeckOrderCardRejected        = "error.special.card_rejected"
	DeckOrderCardMissing         = "error.special.card_missing"
	DeckOrderRegionUnknown       = "error.special.region_unknown"
	DeckOrderNobleUnknown        = "error.special.noble_unknown"
	DeckOrderTaxNotFiefCapital   = "error.special.tax_not_fief_capital"

	GiftOutOfSeason     = "error.gift.out_of_season"
	GiftNoEmbassyToken  = "error.gift.no_embassy_token"
	GiftCardNotInHand   = "error.gift.card_not_in_hand"
	GiftSelf            = "error.gift.self"
	GiftUnknownPlayer   = "error.gift.unknown_player"
	GiftLimitSent       = "error.gift.limit_sent"
	GiftCardKindInvalid = "error.gift.card_kind_invalid"

	AppeasementOutOfSeason      = "error.appeasement.out_of_season"
	AppeasementNotYourCleric    = "error.appeasement.not_your_cleric"
	AppeasementUnknownTerritory = "error.appeasement.unknown_territory"
	AppeasementNotCleric        = "error.appeasement.not_cleric"
	AppeasementNotOwnBishopric  = "error.appeasement.not_own_bishopric"
	AppeasementNotOwnRegion     = "error.appeasement.not_own_region"
	AppeasementAlreadyPlayed    = "error.appeasement.already_played"

	ValidationUnknownNoble                 = "error.validation.unknown_noble"
	ValidationEmptyChain                   = "error.validation.empty_chain"
	ValidationDuplicateOrder               = "error.validation.duplicate_order"
	ValidationInvalidOrderID               = "error.validation.invalid_order_id"
	ValidationInvalidOrderType             = "error.validation.invalid_order_type"
	ValidationInvalidLiaison               = "error.validation.invalid_liaison"
	ValidationUnexpectedNobleAssignments   = "error.validation.unexpected_noble_assignments"
	ValidationUnknownPosition              = "error.validation.unknown_position"
	ValidationUnknownTarget                = "error.validation.unknown_target"
	ValidationUnexpectedTarget             = "error.validation.unexpected_target"
	ValidationMissingTarget                = "error.validation.missing_target"
	ValidationTooManyTargets               = "error.validation.too_many_targets"
	ValidationNotAdjacentAttack            = "error.validation.not_adjacent_attack"
	ValidationNotAdjacentSupport           = "error.validation.not_adjacent_support"
	ValidationNotAdjacentSupportedAttack   = "error.validation.not_adjacent_supported_attack"
	ValidationNotAdjacentManeuver          = "error.validation.not_adjacent_maneuver"
	ValidationSupportSamePosition          = "error.validation.support_same_position"
	ValidationUnknownAssignmentDestination = "error.validation.unknown_assignment_destination"
	ValidationAssignmentDestinationMissing = "error.validation.assignment_destination_missing"
	ValidationUnknownAssignmentNoble       = "error.validation.unknown_assignment_noble"
	ValidationDuplicateAssignmentNoble     = "error.validation.duplicate_assignment_noble"
	ValidationManeuverRestMisplaced        = "error.validation.maneuver_rest_misplaced"
	ValidationManeuverCounts               = "error.validation.maneuver_counts"
	ValidationSacrificeStake               = "error.validation.sacrifice_stake"
	ValidationMultipleWildcards            = "error.validation.multiple_wildcards"
	ValidationTransferAmount               = "error.validation.transfer_amount"
	ValidationTransferShape                = "error.validation.transfer_shape"
	ValidationTransferSamePosition         = "error.validation.transfer_same_position"
	ValidationUnexpectedAmount             = "error.validation.unexpected_amount"

	AssignmentGameNil          = "error.assignment.game_nil"
	AssignmentInvalidState     = "error.assignment.invalid_state"
	AssignmentChainValidation  = "error.assignment.chain_validation"
	AssignmentNobleUnknown     = "error.assignment.noble_unknown"
	AssignmentNobleDungeon     = "error.assignment.noble_dungeon"
	AssignmentEmissionCapacity = "error.assignment.emission_capacity"
	AssignmentNoArmy           = "error.assignment.no_army"
	AssignmentArmyNotOwned     = "error.assignment.army_not_owned"
	AssignmentChainIDInUse     = "error.assignment.chain_id_in_use"
	ReceptionConcurrent        = "error.reception.concurrent"
)

var supportedTags = []language.Tag{language.English, language.French}

func init() {
	register(ErrorChainsInWinter, "chains cannot be submitted during winter", "les chaînes ne peuvent pas être soumises pendant l'hiver")
	register(ErrorWinterOutOfSeason, "the winter sheet can only be submitted in winter; the card orders R N, C N, D N, T N and D C go with the special orders", "la feuille d'hiver ne se soumet qu'en hiver ; les ordres de carte R N, C N, D N, T N et D C se saisissent avec les ordres spéciaux")
	register(ErrorUnknownPlayer, "player %q does not exist", "le joueur %q n'existe pas")
	register(ErrorPlayerRequired, "one player's orders must be submitted at a time", "les ordres d'un seul joueur doivent être soumis à la fois")
	register(ErrorForeignChain, "chain %d belongs to player %q", "la chaîne %d appartient au joueur %q")
	register(ErrorForeignWinter, "winter submission %d belongs to player %q", "la soumission d'hiver %d appartient au joueur %q")
	register(ErrorNobleUnknown, "chain header noble does not exist", "le noble de l'en-tête de chaîne n'existe pas")
	register(ErrorNobleMismatch, "submission noble %q does not match chain header %q", "le noble soumis %q ne correspond pas à l'en-tête de chaîne %q")
	register(ErrorCandidacyTurnOnly, "only candidacies (K E, K P, K R) can be declared during the call to candidacies", "seules les candidatures (K E, K P, K R) se déclarent pendant l'appel aux candidatures")
	register(ErrorCandidacyOutOfTurn, "candidacies are declared during the call to candidacies, not on the winter sheet", "les candidatures se déclarent pendant l'appel aux candidatures, pas sur la feuille d'hiver")
	register(ErrorCandidacyUnknownNoble, "noble %q does not exist", "le noble %q n'existe pas")
	register(ErrorCandidacyNotEligible, "noble %q cannot stand in this election", "le noble %q ne peut pas se présenter à cette élection")
	register(ErrorCandidacyElectionClosed, "no such election is called", "aucune élection de ce type n'est convoquée")
	register(ErrorCandidacyAlreadyFiled, "you already declared a candidacy in this election", "vous avez déjà déclaré une candidature à cette élection")
	register(ErrorNobleNotOwned, "noble %q belongs to player %q", "le noble %q appartient au joueur %q")
	register(ErrorDuplicateEmission, "noble %q appears more than once", "le noble %q apparaît plusieurs fois")
	register(WarningChainReplaced, "this chain replaces the one under way for the army on %q, which is dropped", "cette chaîne remplace celle en cours de l'armée en %q, qui est abandonnée")
	register(WarningStarvingAttack, "the army on %q is starving and cannot attack: this order will fail", "l'armée en %q est affamée et ne peut pas attaquer : cet ordre échouera")
	register(WarningStarvingSupport, "the army on %q is starving and cannot support: this support will count for nothing", "l'armée en %q est affamée et ne peut pas soutenir : ce soutien ne comptera pas")
	register(WarningStarvingTransfer, "the army on %q is starving and cannot transfer: this transfer will fail", "l'armée en %q est affamée et ne peut pas transférer : ce transfert échouera")
	register(WarningPillageNoInfra, "there is nothing to pillage on %q", "il n'y a rien à piller en %q")
	register(WarningPillageRuin, "the infrastructure on %q is a ruin and cannot be pillaged", "l'infrastructure de %q est une ruine et ne peut pas être pillée")
	register(WarningTransferDestination, "the transfer from %q has no valid recipient: the destination does not accept it", "le transfert depuis %q n'a pas de destinataire valide : la destination ne peut pas le recevoir")
	register(WarningTransferOutOfRange, "the destination of the transfer from %q is out of range of the supply grid: this transfer will fail", "la destination du transfert depuis %q est hors de portée de la grille de ravitaillement : ce transfert échouera")
	register(WarningTransferInterceptable, "the transfer from %q crosses %q, held by an army of %q: if that army is still there when the transfer resolves, it takes the stock", "le transfert depuis %q traverse %q, où se tient une armée de %q : si elle y est encore à la résolution, elle prend le stock")
	register(WarningSimulationApprox, "simulation on your own view of the game: hidden cards, dignities and orders of the other houses are not taken into account, so the real outcome may differ", "simulation sur votre propre vue de la partie : les cartes, dignités et ordres cachés des autres maisons ne sont pas pris en compte, l'issue réelle peut différer")
	register(WarningManeuverNobles, "the noble assignments of the order from %q cannot be honored: the order will be invalid", "les affectations de nobles de l'ordre depuis %q ne peuvent pas être respectées : l'ordre sera invalide")
	register(WarningSupportAttacker, "the army on %q attacks this turn: it gives up the defensive support of %q", "l'armée en %q attaque ce tour : elle renonce au soutien défensif de %q")
	register(WarningSupportNoAttack, "the army on %q does not attack %q this turn: the support of %q has nothing to support", "l'armée en %q n'attaque pas %q ce tour : le soutien de %q n'a rien à soutenir")
	register(WarningSupportOpposing, "this support reinforces the army on %q, which belongs to %q and not to you", "ce soutien renforce l'armée en %q, qui appartient à %q et non à toi")
	register(WarningAttackOwnArmy, "the army on %q attacks your own army on %q, which stays in place: it will be dislodged if the attack is the strongest", "l'armée en %q attaque ta propre armée en %q, qui reste en place : elle sera délogée si l'attaque est la plus forte")
	register(WarningRunningChainInapplied, "the chain under way for the army on %q cannot run its %s order this turn: without a new order, the army risks losing its chain", "la chaîne en cours de l'armée en %q ne peut pas exécuter son ordre %s ce tour-ci : sans nouvel ordre, l'armée risque de perdre sa chaîne")
	register(ErrorSupportNoAttack, "the army on %q does not attack %q this turn: its support has nothing to support", "l'armée en %q n'attaque pas %q ce tour : le soutien n'a rien à soutenir")

	register(ParseNoHeader, "an order chain requires a noble header", "une chaîne d'ordres doit commencer par un en-tête de noble")
	register(ParseBadHeader, "the first content line must contain exactly one noble code", "la première ligne de contenu doit contenir exactement un code de noble")
	register(ParseNobleNotFound, "noble code %q does not exist", "le code de noble %q n'existe pas")
	register(ParseOrderSymbolMissing, "an order line must contain an order symbol", "une ligne d'ordre doit contenir un symbole d'ordre")
	register(ParseUnclosedParenthesis, "parentheses must enclose one complete order line", "les parenthèses doivent entourer une ligne d'ordre complète")
	register(ParsePositionRequired, "%s requires a position code", "%s exige un code de position")
	register(ParsePositionOnlyOne, "%s accepts only one position code", "%s n'accepte qu'un seul code de position")
	register(ParseOrderPositionRequired, "an order line requires a position code and order symbol", "une ligne d'ordre exige un code de position et un symbole d'ordre")
	register(ParseUnsupportedOrderSymbol, "%q is not a supported order symbol", "%q n'est pas un symbole d'ordre pris en charge")
	register(ParseDestinationRequired, "%s requires one destination code", "%s exige un code de destination")
	register(ParseDestinationOnlyOne, "%s accepts exactly one destination code", "%s accepte exactement un code de destination")
	register(ParseSupportPositionRequired, "S requires a supported army position", "S exige la position d'une armée soutenue")
	register(ParseOffensiveSupportDestination, "offensive S requires an attack destination after -", "un S offensif exige une destination d'attaque après -")
	register(ParseSupportShape, "S accepts either one supported position or one position and attack destination", "S accepte une position soutenue, ou une position et une destination d'attaque")
	register(ParseOffensiveSupportDash, "offensive S requires - before its attack destination", "un S offensif exige - avant sa destination d'attaque")
	register(ParseManeuverDestinationRequired, "M requires at least one destination code", "M exige au moins un code de destination")
	register(ParseSacrificeStake, "invalid sacrifice %q: a positive troop count is expected", "sacrifice %q invalide : un nombre de troupes positif est attendu")
	register(ParseManeuverCount, "invalid troop count %q: expected /N with N >= 1 or +", "effectif %q invalide : /N avec N >= 1 ou + attendu")
	register(ParseAssignmentEmptyNoble, "a noble assignment contains an empty noble code", "une affectation de nobles contient un code de noble vide")
	register(ParseAssignmentInvalidNoble, "invalid noble code %q in a noble assignment", "code de noble %q invalide dans une affectation de nobles")
	register(ParseAssignmentUnknownNoble, "noble code %q does not exist", "le code de noble %q n'existe pas")
	register(ParseCodeFormat, "%s code %q must contain exactly three uppercase letters", "le code de %s %q doit contenir exactement trois lettres majuscules")
	register(ParseTerritoryUnknown, "territory code %q does not exist", "le code de territoire %q n'existe pas")
	register(ParseTransferAmount, "transfer amount %q must be a positive integer", "le montant du transfert %q doit être un entier positif")
	register(ParseTransferShape, "T requires one destination and one positive amount", "T exige une destination et un montant positif")

	register(WinterOrderShape, "a winter order requires a symbol, a subtype, and one target code", "un ordre d'hiver exige un symbole, un sous-type et un code cible")
	register(WinterOrderTargetOnlyOne, "a winter order accepts exactly one target code", "un ordre d'hiver accepte exactement un code cible")
	register(WinterUnknownSymbol, "unknown winter order symbol %q", "symbole d'ordre d'hiver inconnu : %q")
	register(WinterTerritoryTrigramFormat, "territory code %q must contain exactly three uppercase letters", "le code de territoire %q doit contenir exactement trois lettres majuscules")
	register(WinterTerritoryUnknown, "territory code %q does not exist", "le code de territoire %q n'existe pas")
	register(WinterNobleCodeFormat, "noble code %q must contain exactly three uppercase letters", "le code de noble %q doit contenir exactement trois lettres majuscules")
	register(WinterNobleUnknown, "noble code %q does not exist", "le code de noble %q n'existe pas")
	register(WinterUnknownSubtype, "unknown winter order %s %s", "ordre d'hiver inconnu : %s %s")
	register(WinterTransferShape, "G requires a source, a destination, and an amount", "G exige une source, une destination et un montant")
	register(WinterTransferAmount, "transfer amount %q must be a positive integer", "le montant du transfert %q doit être un entier positif")
	register(WinterMillMaxLevelReached, "the mill has reached its maximum level", "le moulin a atteint son niveau maximal")
	register(WinterFiefShape, "T requires a subtype (N, F, A, X, R, C or D)", "T exige un sous-type (N, F, A, X, R, C ou D)")
	register(WinterFiefFoundShape, "T F requires a noble and at least 3 territory codes, the first being the capital", "T F exige un noble et au moins 3 codes de territoire, le premier étant la capitale")
	register(WinterTransferNobleShape, "H N requires a noble code then a territory, and optionally O or P: H N NNN XXX [O|P]", "H N exige un code de noble puis un territoire, et en option O ou P : H N NNN XXX [O|P]")
	register(WinterMarriageShape, "M N requires two distinct noble codes: your noble, then the one it marries", "M N exige deux codes de noble distincts : votre noble, puis celui qu'il épouse")
	register(WinterRitualShape, "D S, D E and D A require your Witch, Enchantress or Astrologue and a calamity (PE, MT, FA): D S NNN MT", "D S, D E et D A exigent votre Sorcière, Enchanteresse ou Astrologue et une calamité (PE, MT, FA) : D S NNN MT")
	register(WinterRitualDuplicateNoble, "Noble %s already performs a ritual on this sheet: one ritual per noble and per winter", "La noble %s accomplit déjà un rituel sur cette feuille : un rituel par noble et par hiver")
	register(WinterExcommunicationShape, "X E requires the noble to excommunicate; X L the noble to reinstate; X D a spouse of the marriage to dissolve: X E NNN, X L NNN, X D NNN", "X E exige le noble à excommunier ; X L le noble à réintégrer ; X D un époux du mariage à dissoudre : X E NNN, X L NNN, X D NNN")
	register(WinterInquiryShape, "Q requires your cardinal or pope and the investigated noble: Q HHH NNN", "Q exige votre cardinal ou pape puis le noble enquêté : Q HHH NNN")
	register(WinterTrialShape, "J requires your cardinal then the noble put on trial: J HHH NNN", "J exige votre cardinal puis le noble jugé : J HHH NNN")
	register(WinterBuyCardinalShape, "N C requires one of your bishops, optionally followed by a bid", "N C exige un de vos évêques, éventuellement suivi d'une mise")
	register(WinterBuyCardinalBid, "bid %q must be a positive integer", "la mise %q doit être un entier positif")
	register(WinterCandidacyShape, "K E requires your noble then the seed village of the bishopric; K P and K R require your noble", "K E exige votre noble puis le village seed de l'évêché ; K P et K R exigent votre noble")
	register(WinterVoteShape, "V E requires the candidate then the seed village of the bishopric; V P and V R require the candidate", "V E exige le candidat puis le village seed de l'évêché ; V P et V R exigent le candidat")
	register(WinterActionSeasonOnly, "cards are drawn and discarded (T N, D C) in the action seasons, with the special orders; nothing is drawn in winter", "les cartes se piochent et se défaussent (T N, D C) pendant les saisons d'action, avec les ordres spéciaux ; rien ne se pioche en hiver")
	register(WinterNobleDrawShape, "T N takes no argument", "T N ne prend aucun argument")
	register(WinterRecruitNobleShape, "R N requires a noble card code and a castle or village code, optionally followed by EON", "R N exige un code de carte de noble et un code de château ou village, éventuellement suivi de EON")
	register(WinterDiscardNobleShape, "D C takes one card code from your noble hand (noble trigram or dignity code)", "D C prend un code de carte de votre main de nobles (trigramme de noble ou code de dignité)")
	register(WinterClaimShape, "C N requires the code of one of your nobles (the heir) and the code of the noble whose titles it claims", "C N exige le code de l'un de vos nobles (l'héritier) et le code du noble dont il revendique les titres")
	register(WinterDignityShape, "D N requires one of your noble codes and a dignity card code, then a region seed for an abbess", "D N exige un code de l'un de vos nobles et un code de carte de dignité, puis le village seed d'une région pour une abbesse")
	register(WinterFiefAnnexShape, "T X requires a noble, the fief capital code and the annexed territory code", "T X exige un noble, le code de la capitale du fief et le code du territoire annexé")
	register(WinterFiefRankShape, "T R requires a noble and the fief capital code", "T R exige un noble et le code de la capitale du fief")
	register(WinterFiefRenounceClaimShape, "T C requires the code of one of your nobles, the heir whose claim you give up", "T C exige le code de l'un de vos nobles, l'héritier dont vous abandonnez la prétention")
	register(WinterFiefRenounceTitleShape, "T D requires one of your noble codes and the fief capital code", "T D exige un code de l'un de vos nobles et le code de la capitale du fief")
	register(WinterFiefAssignShape, "T A requires a noble and one fief capital code", "T A exige un noble et un code de capitale de fief")
	register(WinterRoyalShape, "W requires a subtype (X, R, F or G)", "W exige un sous-type (X, R, F ou G)")
	register(WinterRoyalAnnexShape, "W X requires the king or regent, the fief capital code and the annexed territory code", "W X exige le roi ou la régente, le code de la capitale du fief et le code du territoire annexé")
	register(WinterRoyalRankShape, "W R requires the king or regent and the fief capital code", "W R exige le roi ou la régente et le code de la capitale du fief")
	register(WinterRoyalFoundShape, "W F requires the king or regent and the capital code of the fief being founded", "W F exige le roi ou la régente et le code de la capitale du fief constitué")
	register(WinterRoyalGrantShape, "W G requires the king or regent, the crown fief capital code and the noble receiving it", "W G exige le roi ou la régente, le code de la capitale du fief de la couronne et le noble qui le reçoit")
	register(DeckOrderShape, "a special order has an invalid shape", "la forme de l'ordre spécial est invalide")
	register(DeckOrderKindUnknown, "unknown special card kind %q", "kind de carte spéciale inconnu : %q")
	register(DeckOrderKindNotPlayable, "card kind %q cannot be used as a player order", "le kind %q ne peut pas être joué comme ordre de joueur")
	register(DeckOrderCardRejected, "the %q card cannot be played: %s", "la carte %q ne peut pas être jouée : %s")
	register(DeckOrderCardMissing, "no %q card in hand for this order", "aucune carte %q en main pour cet ordre")
	register(DeckOrderNobleUnknown, "noble %q does not exist", "le noble %q n'existe pas")
	register(GiftOutOfSeason, "cards are given in the action seasons only", "les cartes se donnent pendant les saisons d'action seulement")
	register(GiftNoEmbassyToken, "you have no embassy token left to give a card", "vous n'avez plus de jeton d'ambassade pour donner une carte")
	register(GiftCardNotInHand, "you hold no card %q to give", "vous ne détenez aucune carte %q à donner")
	register(GiftSelf, "a house cannot give a card to itself", "une maison ne peut pas se donner une carte à elle-même")
	register(GiftUnknownPlayer, "house %q does not exist", "la maison %q n'existe pas")
	register(GiftLimitSent, "a house gives at most one card per turn", "une maison donne au plus une carte par tour")
	register(GiftCardKindInvalid, "card %q cannot be given", "la carte %q ne peut pas être donnée")
	register(AppeasementOutOfSeason, "a revolt appeasement cannot be played in winter", "l'apaisement de révolte ne se joue pas en hiver")
	register(AppeasementNotYourCleric, "%q is not one of your nobles", "%q n'est pas l'un de vos nobles")
	register(AppeasementUnknownTerritory, "territory %q does not belong to any region", "le territoire %q n'appartient à aucune région")
	register(AppeasementNotCleric, "%q holds no active religious title (and is no abbess for the free rite)", "%q ne porte aucun titre religieux actif (ni n'est abbesse pour le rite gratuit)")
	register(AppeasementNotOwnBishopric, "%q is a bishop and can only pay for appeasement in their own bishopric", "%q est évêque et ne peut payer l'apaisement que dans son propre évêché")
	register(AppeasementNotOwnRegion, "%q can only perform the free rite in the region where they stand", "%q ne peut tenter le rite gratuit que dans la région où il se trouve")
	register(AppeasementAlreadyPlayed, "%q already appeases a revolt this turn", "%q apaise déjà une révolte ce tour-ci")
	register(DeckOrderRegionUnknown, "region seed %q does not exist", "le seed de région %q n'existe pas")
	register(DeckOrderTaxNotFiefCapital, "%q is not the capital of a fief: a seigneurial tax targets a fief capital (to tithe a bishopric, write P DI HHH XXX)", "%q n'est pas la capitale d'un fief : la taxe seigneuriale vise une capitale de fief (pour une dîme sur un évêché, écris P DI HHH XXX)")

	register(ValidationUnknownNoble, "noble %q does not exist", "le noble %q n'existe pas")
	register(ValidationEmptyChain, "a chain must contain at least one order", "une chaîne doit contenir au moins un ordre")
	register(ValidationDuplicateOrder, "order id %q is duplicated", "l'identifiant d'ordre %q est dupliqué")
	register(ValidationInvalidOrderID, "an order must have an id", "un ordre doit avoir un identifiant")
	register(ValidationInvalidOrderType, "order type %q is invalid", "le type d'ordre %q est invalide")
	register(ValidationInvalidLiaison, "liaison %q is invalid", "le mode de liaison %q est invalide")
	register(ValidationUnexpectedNobleAssignments, "%s does not accept noble assignments", "%s n'accepte pas d'affectations de nobles")
	register(ValidationUnknownPosition, "position %q does not exist", "la position %q n'existe pas")
	register(ValidationUnknownTarget, "territory target %q does not exist", "la cible de territoire %q n'existe pas")
	register(ValidationUnexpectedTarget, "%s does not accept territory targets", "%s n'accepte pas de cibles de territoire")
	register(ValidationMissingTarget, "%s requires one territory target", "%s exige une cible de territoire")
	register(ValidationTooManyTargets, "%s accepts one territory target", "%s accepte une cible de territoire")
	register(ValidationNotAdjacentAttack, "A target %q is not across a plain border from %q", "la cible A %q n'est pas de l'autre côté d'une frontière simple de %q")
	register(ValidationNotAdjacentSupport, "S target %q is not next to %q across a plain border or a marsh", "la cible S %q n'est pas voisine de %q par une frontière simple ou un marais")
	register(ValidationNotAdjacentSupportedAttack, "S: the supported army %q is not across a plain border from the attack destination %q", "S : l'armée soutenue %q n'est pas de l'autre côté d'une frontière simple de la destination d'attaque %q")
	register(ValidationNotAdjacentManeuver, "M target %q is not next to %q: a maneuver crosses plain borders, marshes and lakes, not mountains", "la cible M %q n'est pas voisine de %q : la manœuvre traverse frontières simples, marais et lacs, pas les montagnes")
	register(ValidationSupportSamePosition, "defensive S cannot support its own position", "un S défensif ne peut pas soutenir sa propre position")
	register(ValidationUnknownAssignmentDestination, "assignment destination %q does not exist", "la destination d'affectation %q n'existe pas")
	register(ValidationAssignmentDestinationMissing, "assignment destination %q is not listed among the order's destinations", "la destination d'affectation %q n'est pas listée parmi les destinations de l'ordre")
	register(ValidationUnknownAssignmentNoble, "assigned noble %q does not exist", "le noble affecté %q n'existe pas")
	register(ValidationDuplicateAssignmentNoble, "noble %q is assigned more than once", "le noble %q est affecté plusieurs fois")
	register(ValidationManeuverRestMisplaced, "M accepts a single + and only on its last destination", "M accepte un seul + et seulement sur sa dernière destination")
	register(ValidationSacrificeStake, "the sacrifice of an attack cannot be negative", "le sacrifice d'une attaque ne peut pas être négatif")
	register(ValidationManeuverCounts, "M destinations need one valid troop count each", "chaque destination de M exige un effectif valide")
	register(ValidationMultipleWildcards, "D and M accept at most one remaining-nobles wildcard", "D et M acceptent au plus un joker pour les nobles restants")
	register(ValidationTransferAmount, "T requires a positive amount", "T exige un montant positif")
	register(ValidationTransferShape, "T requires exactly one destination", "T exige exactement une destination")
	register(ValidationTransferSamePosition, "T cannot target its own position", "T ne peut pas viser sa propre position")
	register(ValidationUnexpectedAmount, "%s does not accept a resource amount", "%s n'accepte pas de montant de ressources")

	register(AssignmentGameNil, "game state is nil", "l'état de partie est absent")
	register(AssignmentInvalidState, "game state is invalid: %s", "l'état de partie est invalide : %s")
	register(AssignmentChainValidation, "chain validation failed: %s", "la validation de la chaîne a échoué : %s")
	register(AssignmentNobleUnknown, "emitting noble %q does not exist", "le noble émetteur %q n'existe pas")
	register(AssignmentNobleDungeon, "noble %q is in a dungeon", "le noble %q est au donjon")
	register(AssignmentEmissionCapacity, "noble %q has already emitted in turn %d", "le noble %q a déjà émis au tour %d")
	register(AssignmentNoArmy, "no army occupies receiving position %q", "aucune armée n'occupe la position de réception %q")
	register(AssignmentArmyNotOwned, "army at receiving position %q belongs to %q, not emitting noble owner %q", "l'armée à la position de réception %q appartient à %q, et non au propriétaire du noble émetteur %q")
	register(AssignmentChainIDInUse, "next chain id %q is already in use", "le prochain identifiant de chaîne %q est déjà utilisé")
	register(ReceptionConcurrent, "concurrent reception: army at %q was targeted by %d chains in turn %d", "réception concurrente : l'armée en %q a été ciblée par %d chaînes au tour %d")
}

func register(key, english, french string) {
	message.SetString(language.English, key, english)
	message.SetString(language.French, key, french)
}

// Normalize accepts language tags such as "en-US" and "fr-FR" while keeping
// the public language surface deliberately limited to English and French.
func Normalize(value string) Language {
	value = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(value, "_", "-")))
	if strings.HasPrefix(value, "fr") {
		return French
	}
	return English
}

// FromRequest chooses an explicit query language first, then the browser's
// Accept-Language preference, and finally English.
func FromRequest(r *http.Request) Language {
	if languageValue := r.URL.Query().Get("lang"); languageValue != "" {
		return Normalize(languageValue)
	}
	tags, _, err := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	if err == nil && len(tags) != 0 {
		_, index, _ := language.NewMatcher(supportedTags).Match(tags...)
		if index >= 0 && index < len(supportedTags) {
			if supportedTags[index] == language.French {
				return French
			}
		}
	}
	return English
}

// Translate renders a catalog message in the requested language.
func Translate(languageValue Language, messageValue Message) string {
	return message.NewPrinter(tag(languageValue)).Sprintf(messageValue.Key, messageValue.Args...)
}

// EnglishText renders the canonical internal English form used by engine
// errors and diagnostics.
func EnglishText(messageValue Message) string {
	return Translate(English, messageValue)
}

func tag(languageValue Language) language.Tag {
	if languageValue == French {
		return language.French
	}
	return language.English
}
