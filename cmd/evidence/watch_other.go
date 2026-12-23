//go:build webview && !darwin

package main

import "evidence/internal/web"

// İzleme modu yalnız macOS'ta (ekran, erişilebilirlik ve pencere görüntüsü).
func watchFlow(srv *web.Server, front func(js string), dispatch func(func())) {}

func watchFinishQuiet() {}
