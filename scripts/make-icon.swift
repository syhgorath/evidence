// Evidence uygulama simgesini çizer (1024×1024 PNG). Dış görsel ya da SF Symbols kullanmaz
// (SF Symbols lisansı uygulama simgesinde kullanımı yasaklar); her şey CoreGraphics yolu.
//
// Kullanım: swift scripts/make-icon.swift assets/icon.png
//
// Tasarım: macOS simge ızgarası (824 pt kare, 100 pt kenar boşluğu), koyu laciverten maviye eğim;
// beyaz vizör köşeleri = yakalama; turuncu işaret = bulgu.

import AppKit
import CoreGraphics

let args = CommandLine.arguments
guard args.count == 2 else {
    FileHandle.standardError.write("kullanım: swift make-icon.swift <çıktı.png>\n".data(using: .utf8)!)
    exit(2)
}

let size = 1024
let cs = CGColorSpace(name: CGColorSpace.sRGB)!
guard let ctx = CGContext(data: nil, width: size, height: size, bitsPerComponent: 8, bytesPerRow: 0,
                          space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) else { exit(1) }

func rgb(_ hex: UInt32, _ a: CGFloat = 1) -> CGColor {
    CGColor(srgbRed: CGFloat((hex >> 16) & 0xff) / 255, green: CGFloat((hex >> 8) & 0xff) / 255,
            blue: CGFloat(hex & 0xff) / 255, alpha: a)
}

// CoreGraphics'te y yukarı doğru artar; aşağıdaki koordinatlar sol alt köşeye göredir.
let tile = CGRect(x: 100, y: 100, width: 824, height: 824)
let tilePath = CGPath(roundedRect: tile, cornerWidth: 186, cornerHeight: 186, transform: nil)

// Gölge (macOS simgelerindeki hafif yükseklik)
ctx.saveGState()
ctx.setShadow(offset: CGSize(width: 0, height: -10), blur: 28, color: rgb(0x000000, 0.30))
ctx.addPath(tilePath)
ctx.setFillColor(rgb(0x1b2650))
ctx.fillPath()
ctx.restoreGState()

// Zemin: sol üstte koyu lacivert → sağ altta mavi
ctx.saveGState()
ctx.addPath(tilePath)
ctx.clip()
let bg = CGGradient(colorsSpace: cs, colors: [rgb(0x1b2650), rgb(0x2a4fb0), rgb(0x3a7bea)] as CFArray,
                    locations: [0, 0.55, 1])!
ctx.drawLinearGradient(bg, start: CGPoint(x: 160, y: 900), end: CGPoint(x: 880, y: 140), options: [])
// üstte yumuşak ışık
let glow = CGGradient(colorsSpace: cs, colors: [rgb(0x9fc0ff, 0.12), rgb(0x9fc0ff, 0)] as CFArray, locations: [0, 1])!
ctx.drawRadialGradient(glow, startCenter: CGPoint(x: 360, y: 860), startRadius: 0,
                       endCenter: CGPoint(x: 360, y: 860), endRadius: 560, options: [])
ctx.restoreGState()

// Vizör köşeleri
let frame = CGRect(x: 262, y: 262, width: 500, height: 500)
let arm: CGFloat = 150
let r: CGFloat = 54
ctx.setStrokeColor(rgb(0xffffff))
ctx.setLineWidth(46)
ctx.setLineCap(.round)
ctx.setLineJoin(.round)
func corner(_ x: CGFloat, _ y: CGFloat, _ dx: CGFloat, _ dy: CGFloat) {
    // (x,y) köşe; dx/dy kolların yönü (+1/-1)
    let p = CGMutablePath()
    p.move(to: CGPoint(x: x, y: y + dy * arm))
    p.addArc(tangent1End: CGPoint(x: x, y: y), tangent2End: CGPoint(x: x + dx * arm, y: y), radius: r)
    p.addLine(to: CGPoint(x: x + dx * arm, y: y))
    ctx.addPath(p)
    ctx.strokePath()
}
corner(frame.minX, frame.maxY, 1, -1) // sol üst
corner(frame.maxX, frame.maxY, -1, -1) // sağ üst
corner(frame.minX, frame.minY, 1, 1) // sol alt
corner(frame.maxX, frame.minY, -1, 1) // sağ alt

// Bulgu işareti: beyaz halkalı turuncu daire, gölgeli
let c = CGPoint(x: 512, y: 512)
ctx.saveGState()
ctx.setShadow(offset: CGSize(width: 0, height: -6), blur: 18, color: rgb(0x0b1230, 0.45))
ctx.setFillColor(rgb(0xffffff))
ctx.fillEllipse(in: CGRect(x: c.x - 112, y: c.y - 112, width: 224, height: 224))
ctx.restoreGState()
let dot = CGGradient(colorsSpace: cs, colors: [rgb(0xffa057), rgb(0xf0642c)] as CFArray, locations: [0, 1])!
ctx.saveGState()
ctx.addEllipse(in: CGRect(x: c.x - 84, y: c.y - 84, width: 168, height: 168))
ctx.clip()
ctx.drawLinearGradient(dot, start: CGPoint(x: c.x, y: c.y + 84), end: CGPoint(x: c.x, y: c.y - 84), options: [])
ctx.restoreGState()

guard let img = ctx.makeImage() else { exit(1) }
let rep = NSBitmapImageRep(cgImage: img)
guard let png = rep.representation(using: .png, properties: [:]) else { exit(1) }
do {
    try png.write(to: URL(fileURLWithPath: args[1]))
} catch {
    FileHandle.standardError.write("yazılamadı: \(error)\n".data(using: .utf8)!)
    exit(1)
}
print("✅ \(args[1])")
