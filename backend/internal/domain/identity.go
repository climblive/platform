package domain

type IdentityCompetitor struct {
	IdentityID    IdentityID
	CompetitionID CompetitionID
	CompetitorID  CompetitorID
}

type CognitoIdentity struct {
	Identity Identity
	Username string
	Subject  string
}

type CognitoClaims struct {
	Username   string `json:"username"`
	Subject    string `json:"sub"`
	Issuer     string `json:"iss"`
	ClientID   string `json:"client_id"`
	TokenUse   string `json:"token_use"`
	Expiration int64  `json:"exp"`
}
