package reporter

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"live-monitor/internal/models"
)

type EmailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type Reporter struct {
	emailConfig EmailConfig
	reportsDir  string
}

func NewReporter(emailConfig EmailConfig) *Reporter {
	reportsDir := "./reports"
	os.MkdirAll(reportsDir, 0755)
	return &Reporter{
		emailConfig: emailConfig,
		reportsDir:  reportsDir,
	}
}

func (r *Reporter) GenerateReport(data models.ReportData) (string, error) {
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s_%s.csv", data.ReportName, data.StreamID, timestamp)
	filepath := filepath.Join(r.reportsDir, filename)

	file, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("create report file failed: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"直播全链路质量监控报表"})
	writer.Write([]string{""})
	writer.Write([]string{"报表名称", data.ReportName})
	writer.Write([]string{"流ID", data.StreamID})
	writer.Write([]string{"流名称", data.StreamName})
	writer.Write([]string{"统计周期", fmt.Sprintf("%s 至 %s", data.StartDate.Format("2006-01-02 15:04:05"), data.EndDate.Format("2006-01-02 15:04:05"))})
	writer.Write([]string{"生成时间", data.GeneratedAt.Format("2006-01-02 15:04:05")})
	writer.Write([]string{""})

	writer.Write([]string{"综合质量评分"})
	writer.Write([]string{"总分", fmt.Sprintf("%.1f", data.QualityScore.OverallScore)})
	writer.Write([]string{"评级", data.QualityScore.Grade})
	writer.Write([]string{""})

	writer.Write([]string{"关键指标统计"})
	writer.Write([]string{"指标", "平均值", "最小值", "最大值"})
	writer.Write([]string{"码率 (Kbps)", fmt.Sprintf("%.2f", data.KeyMetrics.AvgBitrate), fmt.Sprintf("%.2f", data.KeyMetrics.MinBitrate), fmt.Sprintf("%.2f", data.KeyMetrics.MaxBitrate)})
	writer.Write([]string{"丢包率 (%)", fmt.Sprintf("%.2f", data.KeyMetrics.AvgPacketLoss), "-", fmt.Sprintf("%.2f", data.KeyMetrics.MaxPacketLoss)})
	writer.Write([]string{"延迟 (ms)", fmt.Sprintf("%.2f", data.KeyMetrics.AvgLatency), "-", fmt.Sprintf("%.2f", data.KeyMetrics.MaxLatency)})
	writer.Write([]string{"抖动 (ms)", fmt.Sprintf("%.2f", data.KeyMetrics.AvgJitter), "-", fmt.Sprintf("%.2f", data.KeyMetrics.MaxJitter)})
	writer.Write([]string{""})

	writer.Write([]string{"告警记录"})
	writer.Write([]string{"时间", "级别", "节点", "消息"})
	for _, alert := range data.Alerts {
		writer.Write([]string{
			alert.Timestamp.Format("2006-01-02 15:04:05"),
			alert.Severity,
			alert.NodeID,
			alert.Message,
		})
	}

	writer.Write([]string{""})
	writer.Write([]string{"优化建议"})
	for i, rec := range data.QualityScore.Recommendations {
		writer.Write([]string{fmt.Sprintf("%d.", i+1), rec})
	}

	return filepath, nil
}

func (r *Reporter) GenerateJSONReport(data models.ReportData) (string, error) {
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s_%s.json", data.ReportName, data.StreamID, timestamp)
	filepath := filepath.Join(r.reportsDir, filename)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal report failed: %w", err)
	}

	err = os.WriteFile(filepath, jsonData, 0644)
	if err != nil {
		return "", fmt.Errorf("write report file failed: %w", err)
	}

	return filepath, nil
}

func (r *Reporter) SendEmail(recipients []string, subject string, body string, attachments []string) error {
	if r.emailConfig.Host == "" {
		log.Println("Email not configured, skipping send")
		return nil
	}

	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("From: %s\r\n", r.emailConfig.From))
	buf.WriteString(fmt.Sprintf("To: %s\r\n", joinEmails(recipients)))
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString(`Content-Type: multipart/mixed; boundary="BOUNDARY"` + "\r\n\r\n")
	buf.WriteString("--BOUNDARY\r\n")
	buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
	buf.WriteString(body + "\r\n\r\n")

	for _, attachment := range attachments {
		fileData, err := os.ReadFile(attachment)
		if err != nil {
			log.Printf("Read attachment %s failed: %v", attachment, err)
			continue
		}

		buf.WriteString("--BOUNDARY\r\n")
		buf.WriteString(fmt.Sprintf("Content-Type: application/octet-stream; name=\"%s\"\r\n", filepath.Base(attachment)))
		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n\r\n", filepath.Base(attachment)))
		buf.Write(encodeBase64(fileData))
		buf.WriteString("\r\n")
	}

	buf.WriteString("--BOUNDARY--\r\n")

	auth := smtp.PlainAuth("", r.emailConfig.Username, r.emailConfig.Password, r.emailConfig.Host)
	addr := fmt.Sprintf("%s:%d", r.emailConfig.Host, r.emailConfig.Port)

	err := smtp.SendMail(addr, auth, r.emailConfig.From, recipients, buf.Bytes())
	if err != nil {
		return fmt.Errorf("send email failed: %w", err)
	}

	log.Printf("Email sent to %d recipients", len(recipients))
	return nil
}

func (r *Reporter) GenerateReportEmailBody(data models.ReportData) string {
	var body bytes.Buffer

	body.WriteString(fmt.Sprintf("【%s】直播全链路质量监控报表\r\n\r\n", data.ReportName))
	body.WriteString(fmt.Sprintf("流名称: %s\r\n", data.StreamName))
	body.WriteString(fmt.Sprintf("统计周期: %s 至 %s\r\n\r\n", data.StartDate.Format("2006-01-02 15:04"), data.EndDate.Format("2006-01-02 15:04")))

	body.WriteString("========================================\r\n")
	body.WriteString("一、综合质量评分\r\n")
	body.WriteString("========================================\r\n")
	body.WriteString(fmt.Sprintf("总分: %.1f 分 [%s]\r\n\r\n", data.QualityScore.OverallScore, data.QualityScore.Grade))

	body.WriteString("========================================\r\n")
	body.WriteString("二、关键指标统计\r\n")
	body.WriteString("========================================\r\n")
	body.WriteString(fmt.Sprintf("平均码率: %.2f Kbps\r\n", data.KeyMetrics.AvgBitrate))
	body.WriteString(fmt.Sprintf("平均丢包率: %.2f%%\r\n", data.KeyMetrics.AvgPacketLoss))
	body.WriteString(fmt.Sprintf("平均延迟: %.2f ms\r\n", data.KeyMetrics.AvgLatency))
	body.WriteString(fmt.Sprintf("平均抖动: %.2f ms\r\n\r\n", data.KeyMetrics.AvgJitter))

	if len(data.Alerts) > 0 {
		body.WriteString("========================================\r\n")
		body.WriteString(fmt.Sprintf("三、告警记录 (共 %d 条)\r\n", len(data.Alerts)))
		body.WriteString("========================================\r\n")
		for i, alert := range data.Alerts {
			body.WriteString(fmt.Sprintf("%d. [%s] %s - %s\r\n", i+1, alert.Severity, alert.Timestamp.Format("15:04:05"), alert.Message))
		}
		body.WriteString("\r\n")
	}

	if len(data.QualityScore.Recommendations) > 0 {
		body.WriteString("========================================\r\n")
		body.WriteString("四、优化建议\r\n")
		body.WriteString("========================================\r\n")
		for i, rec := range data.QualityScore.Recommendations {
			body.WriteString(fmt.Sprintf("%d. %s\r\n", i+1, rec))
		}
	}

	body.WriteString("\r\n此邮件由系统自动发送，请勿直接回复。\r\n")

	return body.String()
}

func joinEmails(emails []string) string {
	result := ""
	for i, e := range emails {
		if i > 0 {
			result += ", "
		}
		result += e
	}
	return result
}

func encodeBase64(data []byte) []byte {
	const base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var result []byte
	for i := 0; i < len(data); i += 3 {
		var b [3]byte
		var count int
		for j := 0; j < 3 && i+j < len(data); j++ {
			b[j] = data[i+j]
			count++
		}
		if count == 0 {
			break
		}
		result = append(result, base64Chars[b[0]>>2])
		result = append(result, base64Chars[(b[0]&0x3f)<<4|b[1]>>4])
		if count > 1 {
			result = append(result, base64Chars[(b[1]&0x0f)<<2|b[2]>>6])
		} else {
			result = append(result, '=')
		}
		if count > 2 {
			result = append(result, base64Chars[b[2]&0x3f])
		} else {
			result = append(result, '=')
		}
	}
	return result
}

func ParseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
