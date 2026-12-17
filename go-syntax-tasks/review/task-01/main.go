// Найти все ошибки, даже если просто не нравится как написано
// Задача от компании МТС

// Ревью (своими словами):
// Компиляция:
//  1. j объявлена и не используется (declared and not used).
//  2. exists[i] == r1 — у rec есть поле data []byte, слайсы через == сравнивать нельзя,
//     значит и структуру с ними тоже (bytes.Equal для байтов).
// HTTP / JSON:
//  3. Нет http.ListenAndServe — HandleFunc только регистрирует маршрут, main сразу завершается.
//  4. json.Unmarshal(b, r) — раскладывает в запрос r, а не в &r2. Unmarshal пишет по указателю
//     и возвращает только ошибку -> r2 всегда пустой, цикл не выполнится ни разу.
//  5. Ошибки io.ReadAll и json.Unmarshal игнорируются.
//  6. Поля rec с маленькой буквы — json их не видит. Нужно Name, Data + теги json:"name".
//  7. Обработчик ничего не пишет в ответ и не ждёт воркеров — Go сам отдаёт 200 сразу,
//     клиенту врут "всё ок", ошибки базы теряются. Нужно ждать работу и отвечать 500 при ошибке.
//  (r.Body.Close() в обработчике не нужен — тело входящего запроса закрывает сервер.)
// Горутины:
//  8. Канал не закрывается — каждый worker после одного значения висит на range вечно: утечка
//     горутины на каждый элемент каждого запроса. Канал ради одного числа вообще не нужен.
// База:
//  9. Пароль захардкожен в коде — хранить в env/секретах.
// 10. Ошибка sql.Open игнорируется; драйвер pgx не импортирован -> db == nil -> паника на db.Query.
// 11. sql.Open в каждом воркере на каждый элемент и нигде db.Close() — *sql.DB это пул,
//     открыть один раз в main и передавать.
// 12. select * всей таблицы, чтобы проверить одну запись — долго и вся таблица в памяти. Нужен WHERE.
// 13. return при найденном дубле убивает весь воркер — нужен continue.
// 14. Проверка "есть ли" и вставка — две операции: два одновременных запроса оба вставят дубль.
//     Решать на уровне базы: уникальный индекс + INSERT ... ON CONFLICT DO NOTHING.
// 15. Имена r, r1, r2, ich, rec ничего не говорят; внутренний цикл по r лишний; i затеняет внешнюю i.
// Разобрали вместе (SQL ещё не проходил):
// 16. ? — плейсхолдеры MySQL, в Postgres $1, $2.
// 17. В insert аргументы в другом порядке (data, name), чем в Scan (name, data); нет списка колонок.
// 18. rows.Close() нет — соединение не вернётся в пул; rows.Err() и ошибка Scan не проверяются.
// 19. Ошибка db.Exec игнорируется; нет контекста (QueryContext с r.Context()) — запрос к базе
//     не отменится, если клиент ушёл.

package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
)

type rec struct {
	name string
	data []byte
}

func main() {
	http.HandleFunc("/push", func(w http.ResponseWriter, r *http.Request) {
		var r2 []rec
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, r)
		for i := range r2 {
			ch := make(chan int)
			go worker(ch, r2)
			ch <- i
		}
	})
}

func worker(ich chan int, r []rec) {
	for i := range ich {
		r1 := r[i]
		db, _ := sql.Open("pgx", "postgres://jack:secret@pg.example.com:5432/mydb")
		var exists []rec
		rows, err := db.Query(`select * from rectable`)
		if err != nil {
			return
		}
		for rows.Next() {
			r2 := rec{}
			rows.Scan(&r2.name, &r2.data)
			exists = append(exists, r2)
		}
		for i := range exists {
			for j := range r {
				if exists[i] == r1 {
					return
				}
			}
		}
		db.Exec(`insert into rectable values(?,?)`, r1.data, r1.name)
	}
}
