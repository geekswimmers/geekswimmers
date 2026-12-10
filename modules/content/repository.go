package content

import (
	"context"
	"fmt"
	"geekswimmers/storage"
	"os"
)

func LoadMarkdownContent(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func GetQuoteOfTheDay(dayOfYear int, db storage.Database) (*Quote, error) {
	stm := `select count(seq) from quote`
	row := db.QueryRow(context.Background(), stm)
	var count int
	err := row.Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("GetQuoteOfTheDay.count: %v", err)
	}

	if count > 0 {
		stm = `select seq, quote, coalesce(author, '')
				from quote q
				where q.seq = $1`

		seq := getQuoteSequence(dayOfYear, count)
		row = db.QueryRow(context.Background(), stm, seq)

		quote := &Quote{}
		err = row.Scan(&quote.Sequence, &quote.Quote, &quote.Author)
		if err != nil {
			return nil, fmt.Errorf("GetQuoteOfTheDay.quotes: seq: %v, count: %v, dayOfYear: %v, error: %v", seq, count, dayOfYear, err)
		}
		return quote, nil
	}

	return nil, nil
}

func getQuoteSequence(dayOfYear, count int) int {
	seq := (dayOfYear - 1) % count

	if seq == 0 {
		seq = count
	}

	return seq
}

func FindServiceUpdates(db storage.Database) ([]*ServiceUpdate, error) {
	stm := `select su.id, su.title, su.content, su.published
			from service_update su
			order by su.published desc
			limit 5`
	rows, err := db.Query(context.Background(), stm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updates []*ServiceUpdate
	for rows.Next() {
		update := &ServiceUpdate{}
		err = rows.Scan(&update.ID, &update.Title, &update.Content, &update.Published)

		if err != nil && err.Error() != storage.ErrNoRows {
			return nil, err
		}
		updates = append(updates, update)
	}

	return updates, nil
}

func GetServiceUpdate(id int64, db storage.Database) (*ServiceUpdate, error) {
	stm := `select su.title, su.content, su.published
			from service_update su
			where su.id = $1`

	row := db.QueryRow(context.Background(), stm, id)

	serviceUpdate := &ServiceUpdate{}
	err := row.Scan(&serviceUpdate.Title, &serviceUpdate.Content, &serviceUpdate.Published)
	if err != nil {
		return nil, err
	}

	return serviceUpdate, nil
}

func InsertServiceUpdate(serviceUpdate *ServiceUpdate, db storage.Database) error {
	stm := `insert into service_update (title, content, published)
            values ($1, $2, $3)`

	_, err := db.Exec(context.Background(), stm,
		serviceUpdate.Title,
		serviceUpdate.Content,
		serviceUpdate.Published)
	if err != nil {
		return fmt.Errorf("user.InsertServiceUpdate(%v, %v, %v): %v", serviceUpdate.Title,
			serviceUpdate.Content, serviceUpdate.Published, err)
	}
	return nil
}

func SaveServiceUpdate(serviceUpdate *ServiceUpdate, db storage.Database) error {
	stm := `update service_update set title = $1, content = $2, published = $3 
            where id = $4`
	_, err := db.Exec(context.Background(), stm,
		serviceUpdate.Title,
		serviceUpdate.Content,
		serviceUpdate.Published,
		serviceUpdate.ID)
	if err != nil {
		return fmt.Errorf("user.SaveServiceUpdate(%v, %v, %v, %v): %v", serviceUpdate.Title,
			serviceUpdate.Content, serviceUpdate.Published, serviceUpdate.ID, err)
	}
	return nil
}
