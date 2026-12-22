//go:build darwin && cgo

package main

// OCR: macOS Vision (VNRecognizeTextRequest) ile görüntüdeki yazılar. İzin gerektirmez; Türkçe destekleniyorsa
// Türkçe + İngilizce, değilse İngilizce tanınır. Satırlar Vision'ın okuma sırasıyla döner.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework Vision -framework ImageIO -framework CoreGraphics
#import <Foundation/Foundation.h>
#import <Vision/Vision.h>
#import <ImageIO/ImageIO.h>
#include <stdlib.h>
#include <string.h>

// evidenceOCR: PNG/JPEG baytlarından satırlar ("\n" ile). Hata ya da yazı yoksa NULL. free edilmeli.
static char *evidenceOCR(const void *data, int len) {
	@autoreleasepool {
		NSData *d = [NSData dataWithBytes:data length:len];
		CGImageSourceRef src = CGImageSourceCreateWithData((CFDataRef)d, NULL);
		if (src == NULL) return NULL;
		CGImageRef img = CGImageSourceCreateImageAtIndex(src, 0, NULL);
		CFRelease(src);
		if (img == NULL) return NULL;
		VNRecognizeTextRequest *req = [[[VNRecognizeTextRequest alloc] init] autorelease];
		req.recognitionLevel = VNRequestTextRecognitionLevelAccurate;
		req.usesLanguageCorrection = YES;
		NSArray *supported = [req supportedRecognitionLanguagesAndReturnError:nil];
		req.recognitionLanguages = [supported containsObject:@"tr-TR"] ? @[@"tr-TR", @"en-US"] : @[@"en-US"];
		VNImageRequestHandler *h = [[[VNImageRequestHandler alloc] initWithCGImage:img options:@{}] autorelease];
		BOOL ok = [h performRequests:@[req] error:nil];
		CGImageRelease(img);
		if (!ok) return NULL;
		NSMutableArray *lines = [NSMutableArray array];
		for (VNRecognizedTextObservation *o in req.results) {
			VNRecognizedText *t = [[o topCandidates:1] firstObject];
			if (t.string.length) [lines addObject:t.string];
		}
		if (lines.count == 0) return NULL;
		const char *s = [[lines componentsJoinedByString:@"\n"] UTF8String];
		return strdup(s);
	}
}
*/
import "C"

import (
	"strings"
	"unsafe"
)

const ocrSupported = true

// ocrLines: görüntüdeki yazı satırları (yoksa nil).
func ocrLines(img []byte) []string {
	if len(img) == 0 {
		return nil
	}
	cs := C.evidenceOCR(unsafe.Pointer(&img[0]), C.int(len(img)))
	if cs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cs))
	return strings.Split(C.GoString(cs), "\n")
}
