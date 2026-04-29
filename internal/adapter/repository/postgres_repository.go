package adapter

import (
	"context"
	"database/sql"
	"time"

	port "dift_userinfo_go/user-trip-history/internal/interface/repository"
	"dift_userinfo_go/user-trip-history/internal/model"
)

type TripHistoryPostgresRepository struct {
	db *sql.DB
}

var _ port.TripHistoryRepository = (*TripHistoryPostgresRepository)(nil)

func NewTripHistoryPostgresRepository(db *sql.DB) port.TripHistoryRepository {
	return &TripHistoryPostgresRepository{db: db}
}

//
// ===== Command =====
//

func (r *TripHistoryPostgresRepository) UpsertTrip(
	ctx context.Context,
	t model.TripHistory,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, `
INSERT INTO trip_histories
(trip_id,user_id,driver_id,origin_lat,origin_lng,destination_lat,destination_lng,fare,status,start_time,end_time,created_at,updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
ON CONFLICT (trip_id) DO UPDATE SET
driver_id=$3,
origin_lat=$4,
origin_lng=$5,
destination_lat=$6,
destination_lng=$7,
fare=$8,
status=$9,
start_time=$10,
end_time=$11,
updated_at=NOW()
`,
		t.TripID,
		t.UserID,
		t.DriverID,
		t.OriginLat,
		t.OriginLng,
		t.DestinationLat,
		t.DestinationLng,
		t.Fare,
		t.Status,
		t.StartTime,
		t.EndTime,
		t.CreatedAt,
		t.UpdatedAt,
	)

	return err
}

//
// ===== Idempotency Guard =====
//

func (r *TripHistoryPostgresRepository) WasTripCompleted(
	ctx context.Context,
	tripID string,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var status string

	err := r.db.QueryRowContext(ctx, `
SELECT status
FROM trip_histories
WHERE trip_id = $1
`, tripID).Scan(&status)

	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return status == "completed" || status == "COMPLETED", nil
}

//
// ===== Query =====
//

func (r *TripHistoryPostgresRepository) GetUserTrips(
	ctx context.Context,
	userID string,
	limit, offset int32,
) ([]model.TripHistory, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `
SELECT trip_id,user_id,driver_id,origin_lat,origin_lng,
       destination_lat,destination_lng,fare,status,start_time,end_time
FROM trip_histories
WHERE user_id=$1
ORDER BY start_time DESC
LIMIT $2 OFFSET $3
`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.TripHistory
	for rows.Next() {
		var t model.TripHistory
		if err := rows.Scan(
			&t.TripID,
			&t.UserID,
			&t.DriverID,
			&t.OriginLat,
			&t.OriginLng,
			&t.DestinationLat,
			&t.DestinationLng,
			&t.Fare,
			&t.Status,
			&t.StartTime,
			&t.EndTime,
		); err != nil {
			return nil, err
		}
		result = append(result, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *TripHistoryPostgresRepository) CountByUserID(
	ctx context.Context,
	userID string,
) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var total int64
	if err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM trip_histories WHERE user_id = $1`,
		userID,
	).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}
