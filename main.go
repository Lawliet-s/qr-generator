package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	qrcode "github.com/skip2/go-qrcode"
)

type QRItem struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	Label     string    `json:"label"`
	Favorite  bool      `json:"favorite"`
	CreatedAt time.Time `json:"created_at"`
	QRData    string    `json:"qrData"`
	FgColor   string    `json:"fgColor"`
	BgColor   string    `json:"bgColor"`
	Size      int       `json:"size"`
	ECLevel   string    `json:"ecLevel"`
	LogoPath  string    `json:"logoPath"`
}

var (
	history   []QRItem
	historyMu sync.RWMutex
	idCounter int
)

func nextID() string {
	idCounter++
	return fmt.Sprintf("qr_%d", idCounter)
}

func main() {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	execDir, _ := os.Getwd()
	r.Static("/static", filepath.Join(execDir, "static"))
	r.Static("/uploads", filepath.Join(execDir, "uploads"))
	r.LoadHTMLGlob(filepath.Join(execDir, "templates", "*"))

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	api := r.Group("/api")
	{
		api.POST("/generate", handleGenerate)
		api.GET("/history", handleHistory)
		api.PUT("/favorite/:id", handleToggleFavorite)
		api.DELETE("/history/:id", handleDeleteHistory)
		api.POST("/upload-logo", handleUploadLogo)
	}

	r.Run(":8080")
}

type GenerateRequest struct {
	Type     string `json:"type" form:"type"`
	Content  string `json:"content" form:"content"`
	Size     int    `json:"size" form:"size"`
	FgColor  string `json:"fgColor" form:"fgColor"`
	BgColor  string `json:"bgColor" form:"bgColor"`
	ECLevel  string `json:"ecLevel" form:"ecLevel"`
	LogoPath string `json:"logoPath" form:"logoPath"`
	Format   string `json:"format" form:"format"`
	Label    string `json:"label" form:"label"`

	WebsiteURL  string `json:"websiteUrl" form:"websiteUrl"`
	TextContent string `json:"textContent" form:"textContent"`

	WifiSSID       string `json:"wifiSsid" form:"wifiSsid"`
	WifiPassword   string `json:"wifiPassword" form:"wifiPassword"`
	WifiEncryption string `json:"wifiEncryption" form:"wifiEncryption"`

	WhatsAppPhone string `json:"whatsappPhone" form:"whatsappPhone"`

	EmailTo      string `json:"emailTo" form:"emailTo"`
	EmailSubject string `json:"emailSubject" form:"emailSubject"`
	EmailBody    string `json:"emailBody" form:"emailBody"`

	PhoneNumber string `json:"phoneNumber" form:"phoneNumber"`

	SMSPhone    string `json:"smsPhone" form:"smsPhone"`
	SMSMessage  string `json:"smsMessage" form:"smsMessage"`

	VcardName    string `json:"vcardName" form:"vcardName"`
	VcardOrg     string `json:"vcardOrg" form:"vcardOrg"`
	VcardPhone   string `json:"vcardPhone" form:"vcardPhone"`
	VcardEmail   string `json:"vcardEmail" form:"vcardEmail"`
	VcardURL     string `json:"vcardUrl" form:"vcardUrl"`
	VcardAddress string `json:"vcardAddress" form:"vcardAddress"`

	LocationLat string `json:"locationLat" form:"locationLat"`
	LocationLng string `json:"locationLng" form:"locationLng"`

	EventTitle       string `json:"eventTitle" form:"eventTitle"`
	EventStart       string `json:"eventStart" form:"eventStart"`
	EventEnd         string `json:"eventEnd" form:"eventEnd"`
	EventLocation    string `json:"eventLocation" form:"eventLocation"`
	EventDescription string `json:"eventDescription" form:"eventDescription"`

	PDFUrl   string `json:"pdfUrl" form:"pdfUrl"`
	ImageUrl string `json:"imageUrl" form:"imageUrl"`
	VideoUrl string `json:"videoUrl" form:"videoUrl"`
}

func buildQRContent(req GenerateRequest) string {
	switch req.Type {
	case "website":
		url := req.WebsiteURL
		if url == "" {
			return req.Content
		}
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "https://" + url
		}
		return url
	case "text":
		if req.TextContent == "" {
			return req.Content
		}
		return req.TextContent
	case "wifi":
		if req.WifiSSID == "" {
			return req.Content
		}
		enc := strings.ToUpper(req.WifiEncryption)
		if enc == "" || enc == "nopass" {
			return fmt.Sprintf("WIFI:T:nopass;S:%s;;", req.WifiSSID)
		}
		return fmt.Sprintf("WIFI:T:%s;S:%s;P:%s;;", enc, req.WifiSSID, req.WifiPassword)
	case "whatsapp":
		if req.WhatsAppPhone == "" {
			return req.Content
		}
		phone := strings.TrimPrefix(req.WhatsAppPhone, "+")
		phone = strings.TrimPrefix(phone, "62")
		return fmt.Sprintf("https://wa.me/62%s", phone)
	case "email":
		if req.EmailTo == "" {
			return req.Content
		}
		return fmt.Sprintf("mailto:%s?subject=%s&body=%s", req.EmailTo, req.EmailSubject, req.EmailBody)
	case "phone":
		if req.PhoneNumber == "" {
			return req.Content
		}
		phone := req.PhoneNumber
		if !strings.HasPrefix(phone, "+") {
			phone = "+" + phone
		}
		return fmt.Sprintf("tel:%s", phone)
	case "sms":
		if req.SMSPhone == "" {
			return req.Content
		}
		phone := req.SMSPhone
		if !strings.HasPrefix(phone, "+") {
			phone = "+" + phone
		}
		return fmt.Sprintf("SMSTO:%s:%s", phone, req.SMSMessage)
	case "vcard":
		if req.VcardName == "" {
			return req.Content
		}
		return buildVCard(req)
	case "location":
		if req.LocationLat == "" {
			return req.Content
		}
		return fmt.Sprintf("geo:%s,%s", req.LocationLat, req.LocationLng)
	case "event":
		if req.EventTitle == "" {
			return req.Content
		}
		return buildEvent(req)
	case "pdf":
		url := req.PDFUrl
		if url == "" {
			return req.Content
		}
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "https://" + url
		}
		return url
	case "image":
		url := req.ImageUrl
		if url == "" {
			return req.Content
		}
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "https://" + url
		}
		return url
	case "video":
		url := req.VideoUrl
		if url == "" {
			return req.Content
		}
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "https://" + url
		}
		return url
	default:
		return req.Content
	}
}

func buildVCard(req GenerateRequest) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCARD\r\nVERSION:3.0\r\n")
	if req.VcardName != "" {
		b.WriteString(fmt.Sprintf("FN:%s\r\n", req.VcardName))
		parts := strings.SplitN(req.VcardName, " ", 2)
		if len(parts) == 2 {
			b.WriteString(fmt.Sprintf("N:%s;%s;;;\r\n", parts[1], parts[0]))
		} else {
			b.WriteString(fmt.Sprintf("N:%s;;;;\r\n", req.VcardName))
		}
	}
	if req.VcardOrg != "" {
		b.WriteString(fmt.Sprintf("ORG:%s\r\n", req.VcardOrg))
	}
	if req.VcardPhone != "" {
		b.WriteString(fmt.Sprintf("TEL:%s\r\n", req.VcardPhone))
	}
	if req.VcardEmail != "" {
		b.WriteString(fmt.Sprintf("EMAIL:%s\r\n", req.VcardEmail))
	}
	if req.VcardURL != "" {
		b.WriteString(fmt.Sprintf("URL:%s\r\n", req.VcardURL))
	}
	if req.VcardAddress != "" {
		b.WriteString(fmt.Sprintf("ADR:;;%s;;;;\r\n", req.VcardAddress))
	}
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

func buildEvent(req GenerateRequest) string {
	start := req.EventStart
	end := req.EventEnd
	start = strings.NewReplacer("-", "", ":", "", " ", "T").Replace(start)
	end = strings.NewReplacer("-", "", ":", "", " ", "T").Replace(end)

	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\n")
	if req.EventTitle != "" {
		b.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", req.EventTitle))
	}
	if start != "" {
		b.WriteString(fmt.Sprintf("DTSTART:%s\r\n", start))
	}
	if end != "" {
		b.WriteString(fmt.Sprintf("DTEND:%s\r\n", end))
	}
	if req.EventLocation != "" {
		b.WriteString(fmt.Sprintf("LOCATION:%s\r\n", req.EventLocation))
	}
	if req.EventDescription != "" {
		b.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", req.EventDescription))
	}
	b.WriteString("END:VEVENT\r\nEND:VCALENDAR\r\n")
	return b.String()
}

func parseHexColor(s string) color.RGBA {
	if s == "" {
		return color.RGBA{0, 0, 0, 255}
	}
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) == 6 {
		s = "ff" + s
	}
	if len(s) != 8 {
		return color.RGBA{0, 0, 0, 255}
	}
	r, _ := strconv.ParseUint(s[2:4], 16, 8)
	g, _ := strconv.ParseUint(s[4:6], 16, 8)
	b, _ := strconv.ParseUint(s[6:8], 16, 8)
	a, _ := strconv.ParseUint(s[0:2], 16, 8)
	return color.RGBA{uint8(r), uint8(g), uint8(b), uint8(a)}
}

func toECLevel(s string) qrcode.RecoveryLevel {
	switch strings.ToLower(s) {
	case "low", "l":
		return qrcode.Low
	case "medium", "m":
		return qrcode.Medium
	case "high", "h":
		return qrcode.High
	case "quartile", "q":
		return qrcode.Highest
	default:
		return qrcode.Medium
	}
}

func generateQRPNG(content string, size int, fg, bg color.RGBA, ecLevel qrcode.RecoveryLevel, logoPath string) ([]byte, error) {
	qr, err := qrcode.New(content, ecLevel)
	if err != nil {
		return nil, err
	}
	bitmap := qr.Bitmap()
	moduleCount := len(bitmap)

	border := 4
	totalModules := moduleCount + 2*border
	cellSize := float64(size) / float64(totalModules)

	img := image.NewRGBA(image.Rect(0, 0, size, size))

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, bg)
		}
	}

	for row := 0; row < moduleCount; row++ {
		for col := 0; col < moduleCount; col++ {
			if bitmap[row][col] {
				x0 := int(math.Floor(float64(col+border) * cellSize))
				y0 := int(math.Floor(float64(row+border) * cellSize))
				x1 := int(math.Ceil(float64(col+border+1) * cellSize))
				y1 := int(math.Ceil(float64(row+border+1) * cellSize))
				for y := y0; y < y1 && y < size; y++ {
					for x := x0; x < x1 && x < size; x++ {
						img.Set(x, y, fg)
					}
				}
			}
		}
	}

	if logoPath != "" {
		if f, err := os.Open(logoPath); err == nil {
			defer f.Close()
			if logoImg, err := png.Decode(f); err == nil {
				logoSize := size / 4
				logoBounds := image.Rect(
					(size-logoSize)/2,
					(size-logoSize)/2,
					(size+logoSize)/2,
					(size+logoSize)/2,
				)
				draw.Draw(img, logoBounds, logoImg, image.Point{}, draw.Over)
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func generateQRSVG(content string, size int, fg, bg color.RGBA, ecLevel qrcode.RecoveryLevel) (string, error) {
	qr, err := qrcode.New(content, ecLevel)
	if err != nil {
		return "", err
	}
	bitmap := qr.Bitmap()
	moduleCount := len(bitmap)

	border := 4
	totalModules := moduleCount + 2*border
	cellSize := float64(size) / float64(totalModules)

	var b strings.Builder
	fgHex := fmt.Sprintf("#%02x%02x%02x", fg.R, fg.G, fg.B)
	bgHex := fmt.Sprintf("#%02x%02x%02x", bg.R, bg.G, bg.B)

	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, size, size, size, size))
	b.WriteString(fmt.Sprintf(`<rect width="%d" height="%d" fill="%s"/>`, size, size, bgHex))
	b.WriteString(`<g fill="` + fgHex + `">`)

	for row := 0; row < moduleCount; row++ {
		for col := 0; col < moduleCount; col++ {
			if bitmap[row][col] {
				x := math.Floor(float64(col+border) * cellSize)
				y := math.Floor(float64(row+border) * cellSize)
				w := math.Ceil(float64(col+border+1)*cellSize) - x
				h := math.Ceil(float64(row+border+1)*cellSize) - y
				b.WriteString(fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f"/>`, x, y, w, h))
			}
		}
	}

	b.WriteString(`</g></svg>`)
	return b.String(), nil
}

func generateQRPDF(content string, size int, fg, bg color.RGBA, ecLevel qrcode.RecoveryLevel, logoPath string) ([]byte, error) {
	pngData, err := generateQRPNG(content, size, fg, bg, ecLevel, logoPath)
	if err != nil {
		return nil, err
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	reader := bytes.NewReader(pngData)
	imgName := "qr.png"
	pdf.RegisterImageReader(imgName, "png", reader)

	pageW, _ := pdf.GetPageSize()
	imgW := 100.0
	imgH := 100.0
	x := (pageW - imgW) / 2
	y := 50.0

	pdf.Image(imgName, x, y, imgW, imgH, false, "", 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type GenerateResponse struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	QRData   string `json:"qrData"`
	SVGData  string `json:"svgData"`
	PDFData  string `json:"pdfData,omitempty"`
}

func handleGenerate(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if req.Size <= 0 {
		req.Size = 300
	}
	if req.Size > 2000 {
		req.Size = 2000
	}
	if req.FgColor == "" {
		req.FgColor = "#000000"
	}
	if req.BgColor == "" {
		req.BgColor = "#FFFFFF"
	}
	if req.Format == "" {
		req.Format = "png"
	}

	content := buildQRContent(req)
	if content == "" {
		c.JSON(400, gin.H{"error": "content is empty"})
		return
	}

	fg := parseHexColor(req.FgColor)
	bg := parseHexColor(req.BgColor)
	ec := toECLevel(req.ECLevel)

	pngData, err := generateQRPNG(content, req.Size, fg, bg, ec, req.LogoPath)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	svgData, err := generateQRSVG(content, req.Size, fg, bg, ec)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	id := nextID()

	pngBase64 := base64Encode(pngData)

	item := QRItem{
		ID:        id,
		Type:      req.Type,
		Content:   content,
		Label:     req.Label,
		Favorite:  false,
		CreatedAt: time.Now(),
		QRData:    pngBase64,
		FgColor:   req.FgColor,
		BgColor:   req.BgColor,
		Size:      req.Size,
		ECLevel:   req.ECLevel,
		LogoPath:  req.LogoPath,
	}

	historyMu.Lock()
	history = append([]QRItem{item}, history...)
	if len(history) > 100 {
		history = history[:100]
	}
	historyMu.Unlock()

	format := c.Query("dl")
	if format == "png" {
		c.Header("Content-Type", "image/png")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="qrcode_%s.png"`, id))
		c.Data(200, "image/png", pngData)
		return
	}
	if format == "svg" {
		c.Header("Content-Type", "image/svg+xml")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="qrcode_%s.svg"`, id))
		c.Data(200, "image/svg+xml", []byte(svgData))
		return
	}
	if format == "pdf" {
		pdfData, err := generateQRPDF(content, req.Size, fg, bg, ec, req.LogoPath)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.Header("Content-Type", "application/pdf")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="qrcode_%s.pdf"`, id))
		c.Data(200, "application/pdf", pdfData)
		return
	}

	c.JSON(200, GenerateResponse{
		ID:      id,
		Content: content,
		QRData:  pngBase64,
		SVGData: svgData,
	})
}

func base64Encode(data []byte) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var result strings.Builder
	for i := 0; i < len(data); i += 3 {
		var b [3]byte
		var n int
		for j := 0; j < 3; j++ {
			if i+j < len(data) {
				b[j] = data[i+j]
				n++
			}
		}
		val := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
		result.WriteByte(charset[(val>>18)&0x3F])
		result.WriteByte(charset[(val>>12)&0x3F])
		if n >= 2 {
			result.WriteByte(charset[(val>>6)&0x3F])
		} else {
			result.WriteByte('=')
		}
		if n >= 3 {
			result.WriteByte(charset[val&0x3F])
		} else {
			result.WriteByte('=')
		}
	}
	return result.String()
}

func handleHistory(c *gin.Context) {
	historyMu.RLock()
	defer historyMu.RUnlock()

	search := c.Query("search")
	var filtered []QRItem
	for _, item := range history {
		if search == "" || strings.Contains(strings.ToLower(item.Content), strings.ToLower(search)) || strings.Contains(strings.ToLower(item.Label), strings.ToLower(search)) {
			filtered = append(filtered, item)
		}
	}
	if filtered == nil {
		filtered = []QRItem{}
	}
	c.JSON(200, filtered)
}

func handleToggleFavorite(c *gin.Context) {
	id := c.Param("id")
	historyMu.Lock()
	defer historyMu.Unlock()
	for i := range history {
		if history[i].ID == id {
			history[i].Favorite = !history[i].Favorite
			c.JSON(200, gin.H{"id": id, "favorite": history[i].Favorite})
			return
		}
	}
	c.JSON(404, gin.H{"error": "not found"})
}

func handleDeleteHistory(c *gin.Context) {
	id := c.Param("id")
	historyMu.Lock()
	defer historyMu.Unlock()
	for i := range history {
		if history[i].ID == id {
			history = append(history[:i], history[i+1:]...)
			c.JSON(200, gin.H{"message": "deleted"})
			return
		}
	}
	c.JSON(404, gin.H{"error": "not found"})
}

func handleUploadLogo(c *gin.Context) {
	file, err := c.FormFile("logo")
	if err != nil {
		c.JSON(400, gin.H{"error": "no file uploaded"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
		c.JSON(400, gin.H{"error": "only PNG/JPG allowed"})
		return
	}

	filename := fmt.Sprintf("logo_%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join("uploads", filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(500, gin.H{"error": "failed to save file"})
		return
	}

	c.JSON(200, gin.H{"path": "/" + savePath, "filename": filename})
}
