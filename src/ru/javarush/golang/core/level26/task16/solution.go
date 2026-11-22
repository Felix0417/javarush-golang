package main

/*
Представьте, что вы отправляете данные в систему с жёстким лимитом: например, API принимает не больше LIMIT байт, а дальше
отвечает ошибкой. Вам нужно увидеть, что io.Copy умеет возвращать “частичный прогресс”: количество реально записанных
байт до ошибки.

Программа читает из stdin слово "payload" (без пробелов) и целое число byteLimit (LIMIT ≥ 0). Создайте тип limitedWriter,
который реализует io.Writer и пишет данные во внутренний bytes.Buffer, но принимает суммарно не больше byteLimit байтов.
Когда лимит достигнут, Write должен возвращать ошибку с текстом "limit exceeded".

Затем запустите io.Copy(lw, strings.NewReader(payload)) и выведите:
- written (сколько байтов реально записал io.Copy)
- err (с новой строки)
- содержимое внутреннего bytes.Buffer (то, что успело записаться)

Ошибку из io.Copy нужно обогатить контекстом операции через fmt.Errorf("copy to limited writer: %w", err), сохранив
исходную причину через %w.
*/

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var errLimitExceeded = errors.New("limit exceeded")

type limitedWriter struct {
	buf       bytes.Buffer
	byteLimit int
	written   int
}

func (lw *limitedWriter) Write(p []byte) (int, error) {
	// TODO: Реализуйте ограничение суммарной записи в buf по byteLimit.
	// TODO: Если запись выходит за лимит — запишите только доступные байты и верните errLimitExceeded.
	// TODO: Если лимит уже исчерпан — верните (0, errLimitExceeded).
	// TODO: Обновляйте lw.written только на реально записанное количество байт.
	if lw.byteLimit <= 0 {
		return 0, errLimitExceeded
	}

	b, _ := io.CopyN(&lw.buf, bytes.NewReader(p), int64(lw.byteLimit))
	lw.written += int(b)

	if len(p) > lw.byteLimit {
		lw.byteLimit -= int(b)
		return int(b), errLimitExceeded
	}
	lw.byteLimit -= int(b)
	return int(b), nil
}

func main() {
	var payload string
	var byteLimit int
	fmt.Fscan(os.Stdin, &payload, &byteLimit)

	lw := &limitedWriter{byteLimit: byteLimit}

	written, err := io.Copy(lw, strings.NewReader(payload))
	if err != nil {
		err = fmt.Errorf("copy to limited writer: %w", err)
	}

	fmt.Println(written)
	fmt.Println(err)
	fmt.Println(lw.buf.String())
}
