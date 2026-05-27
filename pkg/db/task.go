package db

type Task struct {
	ID      int64  `json:"id" db:"id"`
	Date    string `json:"date" db:"date"`
	Title   string `json:"title" db:"title"`
	Comment string `json:"comment" db:"comment"`
	Repeat  string `json:"repeat" db:"repeat"`
}

// добавление задачи в бд
func AddTask(task *Task) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		task.Date, task.Title, task.Comment, task.Repeat,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// получние задачи из бд
func GetTask(id string) (*Task, error) {
	var task Task
	err := db.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		id,
	).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, err
	}
	
	return &task, nil
}

// обновление задачи в бд
func UpdateTask(task *Task) error {
	_, err := db.Exec(
		`UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID,
	)
	if err != nil {
		return err
	}

	return nil
}

// удаление задачи из бд
func DeleteTask(id string) error {
	_, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	return err
}

// обновление даты задачи 
func UpdateDate(next string, id string) error {
	_, err := db.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next)
	return err
}
