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
		ID:               domain.TicketID(record.ID),
		CompetitionID:    uuid.MustParse(record.CompetitionID),
		RegistrationCode: record.RegistrationCode,
		CompetitorID:     domain.CompetitorID(record.CompetitorID.Int32),
		CreatedAt:        record.CreatedAt,
		ClaimedAt:        record.ClaimedAt.Time,
	}
}

func (d *Database) GetTicketByCode(ctx context.Context, tx domain.Transaction, code string, lock bool) (domain.Ticket, error) {
	var record database.Ticket
	var err error
	if lock {
		if tx == nil {
			return domain.Ticket{}, errors.Wrap(domain.ErrInvalidData, 0)
		}
		record, err = d.WithTx(tx).LockTicketByCode(ctx, code)
	} else {
		record, err = d.WithTx(tx).GetTicketByCode(ctx, code)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Ticket{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Ticket{}, errors.Wrap(err, 0)
	}
	return ticketToDomain(record), nil
}

func (d *Database) GetTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Ticket, error) {
	var records []database.Ticket
	var err error
	if tx == nil {
		records, err = d.WithTx(tx).GetTicketsByCompetition(ctx, competitionID.String())
	} else {
		records, err = d.WithTx(tx).LockTicketsByCompetition(ctx, competitionID.String())
	}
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

func (d *Database) RestoreTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	err := d.WithTx(tx).RestoreTicket(ctx, database.RestoreTicketParams{
		ID:               int32(ticket.ID),
		CompetitionID:    ticket.CompetitionID.String(),
		RegistrationCode: ticket.RegistrationCode,
		CompetitorID:     makeNullInt32(int32(ticket.CompetitorID)),
		CreatedAt:        ticket.CreatedAt,
		ClaimedAt:        makeNullTime(ticket.ClaimedAt),
	})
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

func (d *Database) CountTickets(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) (int, error) {
	count, err := d.WithTx(tx).CountTickets(ctx, competitionID.String())
	if err != nil {
		return 0, errors.Wrap(err, 0)
	}
	return int(count), nil
}

func (d *Database) InsertTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) (domain.Ticket, error) {
	id, err := d.WithTx(tx).InsertTicket(ctx, database.InsertTicketParams{
		CompetitionID:    ticket.CompetitionID.String(),
		RegistrationCode: ticket.RegistrationCode,
		CreatedAt:        ticket.CreatedAt,
	})
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return domain.Ticket{}, errors.Wrap(domain.ErrDuplicate, 0)
	}
	if err != nil {
		return domain.Ticket{}, errors.Wrap(err, 0)
	}
	ticket.ID = domain.TicketID(id)
	return ticket, nil
}

func (d *Database) ClaimTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	rows, err := d.WithTx(tx).ClaimTicket(ctx, database.ClaimTicketParams{
		ID:           int32(ticket.ID),
		CompetitorID: makeNullInt32(int32(ticket.CompetitorID)),
		ClaimedAt:    makeNullTime(ticket.ClaimedAt),
	})
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if rows != 1 {
		return errors.Wrap(domain.ErrAlreadyRegistered, 0)
	}
	return nil
}
