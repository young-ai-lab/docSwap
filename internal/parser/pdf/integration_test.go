// Package pdf 提供 PDF 解析的集成测试
package pdf

import (
	"os"
	"testing"

	"github.com/zhangyang/docSwap/domain"
)

// TestPDFParserIntegration 集成测试：完整测试 PDF 解析流程
func TestPDFParserIntegration(t *testing.T) {
	// 跳过测试如果没有测试文件
	testFiles := []string{
		"../../../examples/15_pdf_integration/test_simple.pdf",
		"../../../examples/15_pdf_integration/test_with_images.pdf",
		"../../../examples/15_pdf_integration/test_multipage.pdf",
		"../../../examples/15_pdf_integration/test_metadata.pdf",
	}

	var foundFile string
	for _, file := range testFiles {
		if _, err := os.Stat(file); err == nil {
			foundFile = file
			break
		}
	}

	if foundFile == "" {
		t.Skip("没有找到测试 PDF 文件。运行 'cd examples/15_pdf_integration && python3 create_test_pdf.py' 创建测试文件")
	}

	t.Run("完整解析流程", func(t *testing.T) {
		parser := NewParser()

		// 1. 验证 PDF
		t.Run("验证PDF", func(t *testing.T) {
			if err := parser.Validate(foundFile); err != nil {
				t.Errorf("验证失败: %v", err)
			}
		})

		// 2. 解析 PDF
		t.Run("解析PDF", func(t *testing.T) {
			doc, err := parser.Parse(foundFile)
			if err != nil {
				t.Fatalf("解析失败: %v", err)
			}

			// 检查基本属性
			if doc.PageCount() <= 0 {
				t.Error("页数应该大于 0")
			}

			pages := doc.Pages()
			if len(pages) != doc.PageCount() {
				t.Errorf("页面数量不匹配: got %d, want %d", len(pages), doc.PageCount())
			}
		})
	})

	t.Run("元数据提取", func(t *testing.T) {
		parser := NewParser()
		doc, err := parser.Parse(foundFile)
		if err != nil {
			t.Fatalf("解析失败: %v", err)
		}

		metadata, err := doc.Metadata()
		if err != nil {
			t.Fatalf("获取元数据失败: %v", err)
		}

		// 检查元数据字段存在
		if metadata.Title == "" && metadata.Author == "" && metadata.Creator == "" {
			t.Log("警告: PDF 没有设置基本元数据")
		}

		if metadata.PageCount <= 0 {
			t.Error("元数据中的页数应该大于 0")
		}

		t.Logf("元数据: 标题=%s, 作者=%s, 页数=%d",
			metadata.Title, metadata.Author, metadata.PageCount)
	})

	t.Run("文本提取", func(t *testing.T) {
		parser := NewParser()
		doc, err := parser.Parse(foundFile)
		if err != nil {
			t.Fatalf("解析失败: %v", err)
		}

		text, err := doc.ExtractText()
		if err != nil {
			t.Fatalf("提取文本失败: %v", err)
		}

		if len(text) == 0 {
			t.Error("提取的文本不应为空")
		}

		t.Logf("提取了 %d 个字符的文本", len(text))

		// 测试带选项的文本提取
		options := &domain.PDFExtractOptions{
			IncludePageNumbers: true,
			PreserveWhitespace: true,
			Concatenate:        true,
		}

		textWithOptions, err := doc.ExtractTextWithOptions(options)
		if err != nil {
			t.Fatalf("提取文本（带选项）失败: %v", err)
		}

		if len(textWithOptions) == 0 {
			t.Error("提取的文本（带选项）不应为空")
		}
	})

	t.Run("页面文本提取", func(t *testing.T) {
		parser := NewParser()
		doc, err := parser.Parse(foundFile)
		if err != nil {
			t.Fatalf("解析失败: %v", err)
		}

		pages := doc.Pages()
		if len(pages) == 0 {
			t.Fatal("没有页面")
		}

		// 测试第一页文本提取
		firstPage := pages[0]
		text, err := firstPage.ExtractText()
		if err != nil {
			t.Fatalf("提取页面文本失败: %v", err)
		}

		t.Logf("第 1 页提取了 %d 个字符", len(text))
	})

	t.Run("页面尺寸", func(t *testing.T) {
		parser := NewParser()
		doc, err := parser.Parse(foundFile)
		if err != nil {
			t.Fatalf("解析失败: %v", err)
		}

		pages := doc.Pages()
		for i, page := range pages {
			if i >= 3 { // 只检查前 3 页
				break
			}

			width := page.Width()
			height := page.Height()

			if width <= 0 || height <= 0 {
				t.Errorf("页面 %d 的尺寸无效: %.2f x %.2f", i+1, width, height)
			}

			t.Logf("页面 %d: %.2f x %.2f 点, 旋转: %d°",
				i+1, width, height, page.Rotation())
		}
	})
}

// TestPDFParserWithImages 测试包含图片的 PDF
func TestPDFParserWithImages(t *testing.T) {
	imagePDF := "../../../examples/15_pdf_integration/test_with_images.pdf"
	if _, err := os.Stat(imagePDF); os.IsNotExist(err) {
		t.Skip("图片测试 PDF 不存在")
	}

	parser := NewParser()
	doc, err := parser.Parse(imagePDF)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	images, err := doc.ExtractImages()
	if err != nil {
		t.Fatalf("提取图片失败: %v", err)
	}

	if len(images) == 0 {
		t.Error("应该包含至少一张图片")
	}

	t.Logf("提取了 %d 张图片", len(images))

	for i, img := range images {
		if img.Width <= 0 || img.Height <= 0 {
			t.Errorf("图片 %d 的尺寸无效: %dx%d", i+1, img.Width, img.Height)
		}

		if len(img.Data) == 0 {
			t.Errorf("图片 %d 的数据为空", i+1)
		}

		if img.MimeType == "" {
			t.Errorf("图片 %d 的 MIME 类型为空", i+1)
		}

		if img.PageIndex <= 0 || img.PageIndex > doc.PageCount() {
			t.Errorf("图片 %d 的页码无效: %d", i+1, img.PageIndex)
		}

		t.Logf("图片 %d: %dx%d %s (%d 字节, 页码 %d)",
			i+1, img.Width, img.Height, img.MimeType, len(img.Data), img.PageIndex)
	}
}

// TestPDFParserMultipage 测试多页 PDF
func TestPDFParserMultipage(t *testing.T) {
	multipagePDF := "../../../examples/15_pdf_integration/test_multipage.pdf"
	if _, err := os.Stat(multipagePDF); os.IsNotExist(err) {
		t.Skip("多页测试 PDF 不存在")
	}

	parser := NewParser()
	doc, err := parser.Parse(multipagePDF)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	pageCount := doc.PageCount()
	if pageCount < 3 {
		t.Errorf("多页 PDF 应该至少有 3 页，实际: %d", pageCount)
	}

	t.Logf("检测到 %d 页", pageCount)

	// 验证每页都可以提取文本
	pages := doc.Pages()
	for i, page := range pages {
		text, err := page.ExtractText()
		if err != nil {
			t.Errorf("第 %d 页提取文本失败: %v", i+1, err)
			continue
		}

		if len(text) == 0 {
			t.Logf("警告: 第 %d 页没有文本", i+1)
		}
	}
}

// TestPDFParserMetadata 测试元数据提取
func TestPDFParserMetadata(t *testing.T) {
	metadataPDF := "../../../examples/15_pdf_integration/test_metadata.pdf"
	if _, err := os.Stat(metadataPDF); os.IsNotExist(err) {
		t.Skip("元数据测试 PDF 不存在")
	}

	parser := NewParser()
	doc, err := parser.Parse(metadataPDF)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	metadata, err := doc.Metadata()
	if err != nil {
		t.Fatalf("获取元数据失败: %v", err)
	}

	// 检查预期的元数据字段
	expectedFields := map[string]string{
		"Title":   "docSwap PDF Parser Test Document",
		"Author":  "docSwap Development Team",
		"Subject": "PDF Parser Testing and Validation",
		"Creator": "docSwap PDF Generator",
	}

	for field, expectedValue := range expectedFields {
		var actualValue string
		switch field {
		case "Title":
			actualValue = metadata.Title
		case "Author":
			actualValue = metadata.Author
		case "Subject":
			actualValue = metadata.Subject
		case "Creator":
			actualValue = metadata.Creator
		}

		if actualValue != expectedValue {
			t.Errorf("%s 不匹配: got %s, want %s", field, actualValue, expectedValue)
		} else {
			t.Logf("✓ %s: %s", field, actualValue)
		}
	}

	if metadata.Keywords == "" {
		t.Error("关键词不应为空")
	} else {
		t.Logf("关键词: %s", metadata.Keywords)
	}
}

// TestPDFParserFromBytes 测试从字节数组解析
func TestPDFParserFromBytes(t *testing.T) {
	testFile := "../../../examples/15_pdf_integration/test_simple.pdf"
	data, err := os.ReadFile(testFile)
	if err != nil {
		t.Skip("无法读取测试 PDF 文件")
	}

	parser := NewParser()
	doc, err := parser.ParseFromBytes(data)
	if err != nil {
		t.Fatalf("从字节数组解析失败: %v", err)
	}

	if doc.PageCount() <= 0 {
		t.Error("页数应该大于 0")
	}

	text, err := doc.ExtractText()
	if err != nil {
		t.Fatalf("提取文本失败: %v", err)
	}

	if len(text) == 0 {
		t.Error("提取的文本不应为空")
	}
}

// BenchmarkPDFParsing 性能基准测试
func BenchmarkPDFParsing(b *testing.B) {
	testFile := "../../../examples/15_pdf_integration/test_simple.pdf"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		b.Skip("测试 PDF 不存在")
	}

	parser := NewParser()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(testFile)
		if err != nil {
			b.Fatalf("解析失败: %v", err)
		}
	}
}

func BenchmarkTextExtraction(b *testing.B) {
	testFile := "../../../examples/15_pdf_integration/test_simple.pdf"
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		b.Skip("测试 PDF 不存在")
	}

	parser := NewParser()
	doc, err := parser.Parse(testFile)
	if err != nil {
		b.Fatalf("解析失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := doc.ExtractText()
		if err != nil {
			b.Fatalf("提取文本失败: %v", err)
		}
	}
}
