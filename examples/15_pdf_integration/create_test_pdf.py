#!/usr/bin/env python3
"""
创建测试用 PDF 文件

此脚本使用 reportlab 库生成包含文本和图片的测试 PDF 文件。
用于测试 docSwap 的 PDF 解析功能。

依赖安装:
    pip install reportlab pillow
"""

from reportlab.pdfgen import canvas
from reportlab.lib.pagesizes import letter, A4
from reportlab.lib.units import inch
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.lib.utils import ImageReader
from PIL import Image, ImageDraw
import io


def create_simple_text_pdf(filename="test_simple.pdf"):
    """创建简单的文本 PDF"""
    c = canvas.Canvas(filename, pagesize=A4)
    width, height = A4

    # 添加标题
    c.setFont("Helvetica-Bold", 24)
    c.drawString(100, height - 100, "docSwap PDF Parser Test")

    # 添加作者信息
    c.setFont("Helvetica", 12)
    c.drawString(100, height - 140, "Author: docSwap Team")
    c.drawString(100, height - 160, "Created: 2025-12-30")
    c.drawString(100, height - 180, "Subject: PDF Parser Testing")

    # 添加段落文本
    text = y = height - 220
    lines = [
        "This is a test PDF document for the docSwap PDF parser.",
        "",
        "The parser can extract:",
        "• Text content from PDF pages",
        "• Metadata (title, author, creation date, etc.)",
        "• Images embedded in the PDF",
        "• Page dimensions and rotation",
        "",
        "Page 1 contains this introductory text.",
        "Page 2 will demonstrate different formatting.",
    ]

    c.setFont("Helvetica", 11)
    for line in lines:
        c.drawString(100, y, line)
        y -= 20

    c.showPage()

    # 第二页
    y = height - 100
    lines_page2 = [
        "Page 2 - Formatting Examples",
        "",
        "Bold text example",
        "Italic text example",
        "",
        "Different font sizes:",
    ]

    for line in lines_page2:
        c.drawString(100, y, line)
        y -= 20

    y -= 10
    for size in [8, 10, 12, 14, 16, 18]:
        c.setFont("Helvetica", size)
        c.drawString(120, y, f"Size {size}pt text")
        y -= size + 5

    c.save()
    print(f"✓ Created: {filename}")


def create_image_pdf(filename="test_with_images.pdf"):
    """创建包含图片的 PDF"""
    c = canvas.Canvas(filename, pagesize=A4)
    width, height = A4

    # 添加标题
    c.setFont("Helvetica-Bold", 20)
    c.drawString(100, height - 80, "PDF with Images")

    c.setFont("Helvetica", 12)
    c.drawString(100, height - 110, "This PDF contains test images for extraction.")

    # 创建测试图片 1 - 红色矩形
    img1 = Image.new('RGB', (200, 150), color='red')
    img1_bytes = io.BytesIO()
    img1.save(img1_bytes, format='PNG')
    img1_bytes.seek(0)

    c.drawImage(ImageReader(img1_bytes), 100, height - 300, width=200, height=150)
    c.drawString(100, height - 320, "Image 1: Red Rectangle (200x150)")

    # 创建测试图片 2 - 蓝色圆形
    img2 = Image.new('RGB', (180, 180), color='white')
    draw = ImageDraw.Draw(img2)
    draw.ellipse([20, 20, 160, 160], fill='blue')
    img2_bytes = io.BytesIO()
    img2.save(img2_bytes, format='PNG')
    img2_bytes.seek(0)

    c.drawImage(ImageReader(img2_bytes), 350, height - 300, width=180, height=180)
    c.drawString(350, height - 320, "Image 2: Blue Circle")

    c.showPage()

    # 第二页 - 更多图片
    c.setFont("Helvetica-Bold", 18)
    c.drawString(100, height - 80, "More Images on Page 2")

    # 创建测试图片 3 - 渐变色矩形
    img3 = Image.new('RGB', (250, 100))
    for x in range(250):
        r = int(255 * (x / 250))
        g = int(255 * (1 - x / 250))
        for y in range(100):
            img3.putpixel((x, y), (r, g, 128))
    img3_bytes = io.BytesIO()
    img3.save(img3_bytes, format='JPEG')
    img3_bytes.seek(0)

    c.drawImage(ImageReader(img3_bytes), 100, height - 200, width=250, height=100)
    c.drawString(100, height - 220, "Image 3: Gradient (JPEG)")

    c.save()
    print(f"✓ Created: {filename}")


def create_multipage_pdf(filename="test_multipage.pdf", num_pages=5):
    """创建多页 PDF"""
    c = canvas.Canvas(filename, pagesize=A4)
    width, height = A4

    for page_num in range(1, num_pages + 1):
        # 标题
        c.setFont("Helvetica-Bold", 20)
        c.drawString(100, height - 80, f"Page {page_num} of {num_pages}")

        c.setFont("Helvetica", 12)
        c.drawString(100, height - 110, f"This is page number {page_num}.")

        # 内容
        y = height - 150
        for i in range(15):
            c.drawString(100, y, f"Line {i+1} on page {page_num}: Some sample text content here.")
            y -= 20

        # 页码信息
        c.setFont("Helvetica", 10)
        c.drawString(width - 100, 30, f"Page {page_num}")

        if page_num < num_pages:
            c.showPage()

    c.save()
    print(f"✓ Created: {filename} ({num_pages} pages)")


def create_metadata_pdf(filename="test_metadata.pdf"):
    """创建带有完整元数据的 PDF"""
    c = canvas.Canvas(filename, pagesize=A4)
    width, height = A4

    # 设置 PDF 元数据
    c.setTitle("docSwap PDF Parser Test Document")
    c.setAuthor("docSwap Development Team")
    c.setSubject("PDF Parser Testing and Validation")
    c.setKeywords("docSwap, PDF, parser, Go, testing, validation")
    c.setCreator("docSwap PDF Generator")
    c.setProducer("reportlab (Python)")

    # 内容
    c.setFont("Helvetica-Bold", 18)
    c.drawString(100, height - 80, "PDF with Complete Metadata")

    c.setFont("Helvetica", 12)
    y = height - 120
    metadata = [
        "This PDF contains complete metadata for testing.",
        "",
        "Metadata fields:",
        "  Title: docSwap PDF Parser Test Document",
        "  Author: docSwap Development Team",
        "  Subject: PDF Parser Testing and Validation",
        "  Keywords: docSwap, PDF, parser, Go, testing, validation",
        "  Creator: docSwap PDF Generator",
        "  Producer: reportlab (Python)",
        "",
        "The parser should extract all these fields.",
    ]

    for line in metadata:
        c.drawString(100, y, line)
        y -= 20

    c.save()
    print(f"✓ Created: {filename}")


def main():
    """创建所有测试 PDF 文件"""
    print("Creating test PDF files...")
    print("=" * 50)

    create_simple_text_pdf("test_simple.pdf")
    create_image_pdf("test_with_images.pdf")
    create_multipage_pdf("test_multipage.pdf", num_pages=5)
    create_metadata_pdf("test_metadata.pdf")

    print("=" * 50)
    print("\nAll test PDF files created successfully!")
    print("\nYou can now test the PDF parser with:")
    print("  go run pdf_parser_demo.go test_simple.pdf")
    print("  go run pdf_parser_demo.go test_with_images.pdf")
    print("  go run pdf_parser_demo.go test_multipage.pdf")
    print("  go run pdf_parser_demo.go test_metadata.pdf")


if __name__ == "__main__":
    main()
