package postgres

import (
	"errors"
	"log"
	"os"
	"testing"

	"gcpaccesss-svc-accesss/internal/domain/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPostgresAccessRepositoryCRUD(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		log.Fatal("set POSTGRES_TEST_DSN to run the PostgreSQL integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get underlying database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close database connection: %v", err)
		}
	})
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	repository := NewPostgresAccessRepository(db)
	access, err := models.NewAccess("repo-test-user", "repo-test-password", "Repository Test")
	if err != nil {
		t.Fatalf("create test access: %v", err)
	}

	saved := false
	t.Cleanup(func() {
		if saved {
			if err := db.Where("id = ?", access.ID.Value()).Delete(&accessRecord{}).Error; err != nil {
				t.Errorf("clean up test access: %v", err)
			}
		}
	})

	if err := repository.Save(access); err != nil {
		t.Fatalf("save access: %v", err)
	}
	saved = true

	got, err := repository.Get(access.ID)
	if err != nil {
		t.Fatalf("get saved access: %v", err)
	}
	if got.ID.Value() != access.ID.Value() ||
		got.Username.Value() != access.Username.Value() ||
		got.Password.Value() != access.Password.Value() ||
		got.Name.Value() != access.Name.Value() ||
		got.CreatedAt.IsZero() ||
		got.UpdatedAt.IsZero() {
		t.Fatalf("loaded access does not match saved value: got %+v, want %+v", got, access)
	}
	savedUpdatedAt := got.UpdatedAt

	gotFromUsername, err := repository.GetFromUsername(access.Username.Value())
	if err != nil {
		t.Fatalf("get access by username: %v", err)
	}
	if gotFromUsername.ID.Value() != access.ID.Value() {
		t.Fatalf("GetFromUsername returned ID %q, want %q", gotFromUsername.ID.Value(), access.ID.Value())
	}

	updated, err := models.NewAccess("updated-repo-user", "updated-repo-password", "Updated Repository Test")
	if err != nil {
		t.Fatalf("create updated test access: %v", err)
	}
	updated.ID = access.ID

	if err := repository.Update(updated); err != nil {
		t.Fatalf("update access: %v", err)
	}

	got, err = repository.Get(updated.ID)
	if err != nil {
		t.Fatalf("get updated access: %v", err)
	}
	if got.Username.Value() != updated.Username.Value() ||
		got.Password.Value() != updated.Password.Value() ||
		got.Name.Value() != updated.Name.Value() ||
		!got.UpdatedAt.After(savedUpdatedAt) {
		t.Fatalf("loaded access was not updated: got %+v, want %+v", got, updated)
	}

	gotFromUsername, err = repository.GetFromUsername(updated.Username.Value())
	if err != nil {
		t.Fatalf("get updated access by username: %v", err)
	}
	if gotFromUsername.ID.Value() != updated.ID.Value() {
		t.Fatalf("GetFromUsername returned ID %q, want %q", gotFromUsername.ID.Value(), updated.ID.Value())
	}

	if _, err := repository.GetFromUsername("missing-repository-user"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get missing access error = %v, want %v", err, gorm.ErrRecordNotFound)
	}
}
