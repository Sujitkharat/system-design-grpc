package repository

import (
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestCreateOrder_Idempotency(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := &OrderRepository{DB: db}

	userID := uuid.New().String()
	product := "test-product"
	quantity := int32(1)
	price := 10.0

	// 1. First request - Create new order
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT order_id FROM idempotency_keys WHERE key = \$1`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnError(sql.ErrNoRows)

	mock.ExpectExec(`INSERT INTO orders`).
		WithArgs(sqlmock.AnyArg(), userID, product, quantity, price, "CREATED").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec(`INSERT INTO idempotency_keys`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	order1, err := repo.Create(userID, product, quantity, price)
	if err != nil {
		t.Errorf("First Create failed: %v", err)
	}

	// 2. Second request - Same details, should return existing order
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT order_id FROM idempotency_keys WHERE key = \$1`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"order_id"}).AddRow(order1.ID))

	mock.ExpectQuery(`SELECT id, user_id, product_name, quantity, price, status, created_at FROM orders WHERE id=\$1`).
		WithArgs(order1.ID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "product_name", "quantity", "price", "status", "created_at"}).
			AddRow(order1.ID, userID, product, quantity, price, "CREATED", time.Now()))

	order2, err := repo.Create(userID, product, quantity, price)
	if err != nil {
		t.Errorf("Second Create failed: %v", err)
	}

	if order1.ID != order2.ID {
		t.Errorf("Expected same order IDs, got %s and %s", order1.ID, order2.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unmet mock expectations: %s", err)
	}
}
