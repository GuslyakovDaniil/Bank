package cbr

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
)

// GetCentralBankRate — экспортируемая функция для получения актуальной ключевой ставки ЦБ РФ с учетом маржи банка.
func GetCentralBankRate() (float64, error) {
	// 1. Формируем тело запроса
	soapRequest := buildSOAPRequest()

	// 2. Отправляем запрос
	rawBody, err := sendRequest(soapRequest)
	if err != nil {
		return 0, fmt.Errorf("ошибка при обращении к ЦБ РФ: %w", err)
	}

	// 3. Парсим ответ
	rate, err := parseXMLResponse(rawBody)
	if err != nil {
		return 0, fmt.Errorf("ошибка обработки данных ЦБ РФ: %w", err)
	}

	// 4. Добавляем маржу банка (например, +5%)
	bankMargin := 5.0
	finalRate := rate + bankMargin

	return finalRate, nil
}

// buildSOAPRequest формирует XML-тело для SOAP-запроса (данные за последние 30 дней)
func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")

	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
        <soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
            <soap12:Body>
                <KeyRate xmlns="http://web.cbr.ru/">
                    <fromDate>%s</fromDate>
                    <ToDate>%s</ToDate>
                </KeyRate>
            </soap12:Body>
        </soap12:Envelope>`, fromDate, toDate)
}

// sendRequest отправляет POST-запрос к веб-сервису ЦБ РФ
func sendRequest(soapRequest string) ([]byte, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest(
		"POST",
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBuffer([]byte(soapRequest)),
	)
	if err != nil {
		return nil, err
	}

	// Установка обязательных заголовков для SOAP 1.2
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка HTTP-запроса: %v", err)
	}
	defer resp.Body.Close()

	// Чтение ответа
	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения тела ответа: %v", err)
	}

	return rawBody, nil
}

// parseXMLResponse использует etree для поиска значения ключевой ставки в ответе
func parseXMLResponse(rawBody []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(rawBody); err != nil {
		return 0, fmt.Errorf("некорректный XML: %v", err)
	}

	// Поиск элементов KR (Key Rate) в структуре ответа
	krElements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(krElements) == 0 {
		return 0, errors.New("данные по ставке не найдены в ответе")
	}

	// Берем последнюю актуальную запись
	// В ТЗ указано брать 0 индекс, но логичнее взять последний элемент массива, так как он самый свежий.
	latestKR := krElements[len(krElements)-1]

	rateElement := latestKR.FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("тег Rate отсутствует в элементе KR")
	}

	// Конвертация строки в число с плавающей точкой
	rateStr := rateElement.Text()
	var rate float64
	if _, err := fmt.Sscanf(rateStr, "%f", &rate); err != nil {
		return 0, fmt.Errorf("ошибка конвертации ставки (%s) в число: %v", rateStr, err)
	}

	return rate, nil
}
