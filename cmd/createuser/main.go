// Command createuser creates a DM or player account.
//
//	DATABASE_URL=file:craftingo.db go run ./cmd/createuser -username dm -password secret -role dm
//	DATABASE_URL=file:craftingo.db go run ./cmd/createuser -username aragorn -password secret -role player -dm dm
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"github.com/Nico-DM/craftingo/internal/auth"
	"github.com/Nico-DM/craftingo/internal/catalog"
	"github.com/Nico-DM/craftingo/internal/database"
)

func main() {
	username := flag.String("username", "", "account name")
	password := flag.String("password", "", "password (min 6 chars)")
	role := flag.String("role", "player", "dm or player")
	dmName := flag.String("dm", "", "for players: assign to this DM's campaign")
	flag.Parse()

	if *username == "" || len(*password) < 6 || (*role != "dm" && *role != "player") {
		fmt.Println("usage: createuser -username NAME -password PASS -role dm|player [-dm DM_USERNAME]")
		os.Exit(2)
	}

	_ = godotenv.Load(".env")
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	db, err := catalog.OpenDB(dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	hash, err := auth.HashPassword(*password)
	if err != nil {
		log.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	ctx := context.Background()
	q := database.For(db)

	var campaignID sql.NullString
	if *dmName != "" {
		if *role != "player" {
			log.Fatal("-dm only applies to player accounts")
		}
		dm, err := q.GetUserByUsername(ctx, *dmName)
		if err != nil || dm.Role != "dm" {
			log.Fatalf("%q is not a DM account", *dmName)
		}
		campaign, err := ensureCampaign(ctx, q, dm, now)
		if err != nil {
			log.Fatal(err)
		}
		campaignID = sql.NullString{String: campaign.ID, Valid: true}
	}

	u, err := q.CreateUser(ctx, database.CreateUserParams{
		ID: uuid.NewString(), Username: *username, PasswordHash: hash, Role: *role,
		CampaignID: campaignID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		log.Fatal(err)
	}
	if *role == "dm" {
		if _, err := ensureCampaign(ctx, q, u, now); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("created %s (%s)\n", u.Username, u.Role)
}

// ensureCampaign returns the DM's campaign, creating a default one when the
// account predates campaigns or was created outside the server.
func ensureCampaign(ctx context.Context, q *database.Queries, dm database.User, now string) (database.Campaign, error) {
	c, err := q.GetCampaignByDM(ctx, dm.ID)
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return database.Campaign{}, err
	}
	name := strings.TrimSpace(dm.Username)
	if name == "" {
		name = "Campaign"
	} else {
		name += "'s campaign"
	}
	c, err = q.CreateCampaign(ctx, database.CreateCampaignParams{
		ID: uuid.NewString(), DmID: dm.ID, Name: name, CreatedAt: now, UpdatedAt: now,
	})
	if err == nil {
		return c, nil
	}
	if existing, getErr := q.GetCampaignByDM(ctx, dm.ID); getErr == nil {
		return existing, nil
	}
	return database.Campaign{}, err
}
