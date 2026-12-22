#pragma once

#include <stdint.h>
#include <stdlib.h>

#if defined(_MSC_VER)
    #define ASPOSE_PDF_GO_SHARED_API __declspec(dllexport)
#elif defined(__GNUC__)
    #define ASPOSE_PDF_GO_SHARED_API __attribute__((visibility("default")))
#else
    #define ASPOSE_PDF_GO_SHARED_API
#endif

#if defined(_MSC_VER)
    #define strdup _strdup
#endif

#ifdef __cplusplus
extern "C" {
#endif
    ASPOSE_PDF_GO_SHARED_API void* PDFDocument_New(const char** error);
    ASPOSE_PDF_GO_SHARED_API void* PDFDocument_Open(const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void* PDFDocument_Open_With_Password(const char* filename, const char *password, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Release(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API const char* PDFDocument_About(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_set_License(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_As(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API const char* PDFDocument_ExtractText(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Optimize(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Repair(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_OptimizeResource(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Grayscale(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Flatten(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveAnnotations(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveAttachments(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveBlankPages(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveBookmarks(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveHiddenText(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveImages(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveJavaScripts(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveTables(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveWatermarks(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveTextHeaders(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveTextFooters(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_set_Background(void* pdfdocumentclass, int r, int g, int b, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Rotate(void* pdfdocumentclass, int rotation, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Crop(void* pdfdocumentclass, double margin, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_get_WordCount(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_get_CharacterCount(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_ReplaceText(void* pdfdocumentclass, const char* findText, const char* replaceText, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_ReplaceFont(void* pdfdocumentclass, const char* findFontName, const char* replaceFontName, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_AddPageNum(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_AddTextHeader(void* pdfdocumentclass, const char* header, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_AddTextFooter(void* pdfdocumentclass, const char* footer, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_AddWatermark(void* pdfdocumentclass, const char* text, const char* fontName, double fontSize, const char* foregroundColor, int xPosition, int yPosition, int rotation, int isBackground, double opacity, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_EmbedFonts(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_UnembedFonts(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_OptimizeFileSize(void* pdfdocumentclass, int imageQuality, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_DocX(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Doc(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_XlsX(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_PptX(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Xps(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Txt(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Epub(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_TeX(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Markdown(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Booklet(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_NUp(void* pdfdocumentclass, const char* filename, int columns, int rows, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Tiff(void* pdfdocumentclass, int resolutionDPI, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_DocXEnhanced(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_SvgZip(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Export_Fdf(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Export_Xfdf(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Export_Xml(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Append(void* pdfdocumentclass, const void* otherpdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_AppendPages(void* pdfdocumentclass, const void* otherpdfdocumentclass, const char* pagerange, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Save_Memory(void* pdfdocumentclass, unsigned char** bufferOut, int* sizeOut, const char** error);
    ASPOSE_PDF_GO_SHARED_API const char* PDFDocument_get_MetaInfo(void* pdfdocumentclass, const char* key, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_set_MetaInfo(void* pdfdocumentclass, const char* key, const char* value, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_ClearMetaInfo(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Encrypt(void* pdfdocumentclass, const char* userPassword, const char* ownerPassword, int permissions, int cryptoAlgorithm, int usePdf20, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Decrypt(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_set_Permissions(void* pdfdocumentclass, const char* userPassword, const char* ownerPassword, int permissions, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_get_Permissions(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_is_PdfaCompliant(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_is_PdfUaCompliant(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemovePdfaCompliance(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemovePdfUaCompliance(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_Convert(void* pdfdocumentclass, const char** outputLog, int pdfFormat, int convertErrorAction, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_Validate(void* pdfdocumentclass, const char** outputLog, int pdfFormat, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_is_Linearized(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_is_Encrypted(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_is_Signed(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_SignPKCS7(void* pdfdocumentclass, int num, const uint8_t* signData, int signLen, const char* pswSign, int setXIndent, int setYIndent, int setHeight, int setWidth, const char* reason, const char* contact, const char* location, int isVisible, const uint8_t* appearanceData, int appearanceLen, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_SignPKCS7Detached(void* pdfdocumentclass, int num, const uint8_t* signData, int signLen, const char* pswSign, int setXIndent, int setYIndent, int setHeight, int setWidth, const char* reason, const char* contact, const char* location, int isVisible, const uint8_t* appearanceData, int appearanceLen, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RemoveSigns(void* pdfdocumentclass, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API const char* PDFDocument_VerifySigns(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_ReversePages(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_ReorderPages(void* pdfdocumentclass, const int* pagesArray, int pagesArrayLen, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_RedactText(void* pdfdocumentclass, const char* searchPattern, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_AddStamp(void* pdfdocumentclass, const char* alternativeText, const uint8_t* imageData, int imageLen, int isBackground, int xIndent, int yIndent, int height, int width, int rotation, double opacity, const char** error);
    ASPOSE_PDF_GO_SHARED_API const char* PDFDocument_GetFonts(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_Page_get_Count(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_Add(void* pdfdocumentclass, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_Insert(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_Delete(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_Jpg(void* pdfdocumentclass, int num, int resolutionDPI, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_Png(void* pdfdocumentclass, int num, int resolutionDPI, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_Bmp(void* pdfdocumentclass, int num, int resolutionDPI, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_Tiff(void* pdfdocumentclass, int num, int resolutionDPI, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_DICOM(void* pdfdocumentclass, int num, int resolutionDPI, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_Svg(void* pdfdocumentclass, int num, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_to_Pdf(void* pdfdocumentclass, int num, const char* filename, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_Grayscale(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_Rotate(void* pdfdocumentclass, int num, int rotation, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_Crop(void* pdfdocumentclass, int num, double margin, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_ReplaceText(void* pdfdocumentclass, int num, const char* findText, const char* replaceText, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_ReplaceFont(void* pdfdocumentclass, int num, const char* findFontName, const char* replaceFontName, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_AddText(void* pdfdocumentclass, int num, const char* addText, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_set_Size(void* pdfdocumentclass, int num, int pageSize, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_Page_get_WordCount(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_Page_get_CharacterCount(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API int PDFDocument_Page_is_Blank(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_AddPageNum(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_AddTextHeader(void* pdfdocumentclass, int num, const char* header, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_AddTextFooter(void* pdfdocumentclass, int num, const char* footer, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_AddWatermark(void* pdfdocumentclass, int num, const char* text, const char* fontName, double fontSize, const char* foregroundColor, int xPosition, int yPosition, int rotation, int isBackground, double opacity, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveAnnotations(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveHiddenText(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveImages(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveTables(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveWatermarks(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveTextHeaders(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_RemoveTextFooters(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_MergeLayers(void* pdfdocumentclass, int num, const char* newLayerName, const char** error);
    ASPOSE_PDF_GO_SHARED_API const char* PDFDocument_Page_Layers(void* pdfdocumentclass, int num, const char** error);
    ASPOSE_PDF_GO_SHARED_API void PDFDocument_Page_AddStamp(void* pdfdocumentclass, int num, const char* alternativeText, const uint8_t* imageData, int imageLen, int isBackground, int xIndent, int yIndent, int height, int width, int rotation, double opacity, const char** error);

#ifdef __cplusplus
}
#endif

#ifdef __cplusplus
extern "C" {
#endif
    ASPOSE_PDF_GO_SHARED_API void c_free_string(char* str);
    ASPOSE_PDF_GO_SHARED_API void c_free_buffer(void* buffer);
#ifdef __cplusplus
}
#endif
