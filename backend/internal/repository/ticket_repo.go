package repository

import (
	"context"
	"database/sql"
	"uuid"

	"github.com/climblive/platform/backend/internal/database"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
	"github.com/go-sql-driver/mysql"
)

func ticketToDomain(record database.Ticket) domain.Ticket {
	return domain.Ticket{
		ID:               uuid.MustParse(record.ID),
		Number:           int(record.Number),
		CompetitionID:    uuid.MustParse(record.CompetitionID),
		RegistrationCode: record.RegistrationCode,
		CompetitorID:     domain.CompetitorID(record.CompetitorID.Int32),
		CreatedAt:        record.CreatedAt,
		ClaimedAt:        record.ClaimedAt.Time,
	}
}

func (d *Database) GetTicketByCode(ctx context.Context, tx domain.Transaction, code string) (domain.Ticket, error) {
	record, err := d.WithTx(tx).GetTicketByCode(ctx, code)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Ticket{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Ticket{}, errors.Wrap(err, 0)
	}
	return ticketToDomain(record), nil
}

func (d *Database) LockTicketByCode(ctx context.Context, tx domain.Transaction, code string) (domain.Ticket, error) {
	if tx == nil {
		return domain.Ticket{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	record, err := d.WithTx(tx).LockTicketByCode(ctx, code)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Ticket{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Ticket{}, errors.Wrap(err, 0)
	}
	return ticketToDomain(record), nil
}

func (d *Database) GetTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Ticket, error) {
	records, err := d.WithTx(tx).GetTicketsByCompetition(ctx, competitionID.String())
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	tickets := make([]domain.Ticket, 0, len(records))
	for _, record := range records {
		tickets = append(tickets, ticketToDomain(record))
	}
	return tickets, nil
}

func (d *Database) LockTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Ticket, error) {
	if tx == nil {
		return nil, errors.Wrap(domain.ErrInvalidData, 0)
	}
	records, err := d.WithTx(tx).LockTicketsByCompetition(ctx, competitionID.String())
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	tickets := make([]domain.Ticket, 0, len(records))
	for _, record := range records {
		tickets = append(tickets, ticketToDomain(record))
	}
	return tickets, nil
}

func (d *Database) DeleteTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).DeleteTicketsByCompetition(ctx, competitionID.String()); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) StoreTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	params := database.InsertTicketParams{
		ID:               ticket.ID.String(),
		Number:           int32(ticket.Number),
		CompetitionID:    ticket.CompetitionID.String(),
		RegistrationCode: ticket.RegistrationCode,
		CompetitorID:     makeNullInt32(int32(ticket.CompetitorID)),
		CreatedAt:        ticket.CreatedAt,
		ClaimedAt:        makeNullTime(ticket.ClaimedAt),
	}
	_, err := d.WithTx(tx).GetTicket(ctx, ticket.ID.String())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		err = d.WithTx(tx).InsertTicket(ctx, params)
	case err == nil:
		err = d.WithTx(tx).UpdateTicket(ctx, database.UpdateTicketParams{
			ID:               params.ID,
			Number:           params.Number,
			CompetitionID:    params.CompetitionID,
			RegistrationCode: params.RegistrationCode,
			CompetitorID:     params.CompetitorID,
			CreatedAt:        params.CreatedAt,
			ClaimedAt:        params.ClaimedAt,
		})
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return errors.Wrap(domain.ErrDuplicate, 0)
	}
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) LockCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	_, err := d.WithTx(tx).LockCompetition(ctx, competitionID.String())
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}
