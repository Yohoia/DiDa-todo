import AppKit
import CoreText

let root = URL(fileURLWithPath: CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "marketing/launch")
let fontURL = URL(fileURLWithPath: "internal/app/assets/fonts/GreatVibes-Regular.ttf")
CTFontManagerRegisterFontsForURL(fontURL as CFURL, .process, nil)
let ink = NSColor(calibratedRed: 0.22, green: 0.24, blue: 0.25, alpha: 1)
let muted = NSColor(calibratedRed: 0.40, green: 0.41, blue: 0.40, alpha: 1)
func rect(_ x: CGFloat,_ y: CGFloat,_ w: CGFloat,_ h: CGFloat)->NSRect { NSRect(x:x,y:y,width:w,height:h) }
func text(_ s:String,_ x:CGFloat,_ y:CGFloat,_ size:CGFloat,_ width:CGFloat,_ weight:NSFont.Weight = .regular,_ color:NSColor = ink,_ family:String? = nil) {
 let font = family.flatMap { NSFont(name:$0,size:size) } ?? NSFont.systemFont(ofSize:size,weight:weight)
 let p=NSMutableParagraphStyle();p.lineSpacing=size*0.15
 (s as NSString).draw(in:rect(x,y,width,500),withAttributes:[.font:font,.foregroundColor:color,.paragraphStyle:p])
}
func image(_ name:String,_ frame:NSRect) {
 let img=NSImage(contentsOf:root.appendingPathComponent("assets/"+name))!
 img.draw(in:frame,from:.zero,operation:.sourceOver,fraction:1,respectFlipped:true,hints:[.interpolation:NSImageInterpolation.high])
}
func panel(_ name:String,_ frame:NSRect) {
 NSGraphicsContext.saveGraphicsState()
 let path=NSBezierPath(roundedRect:frame,xRadius:frame.width*24/380,yRadius:frame.width*24/380)
 let shadow=NSShadow();shadow.shadowColor=NSColor.black.withAlphaComponent(0.14);shadow.shadowBlurRadius=38;shadow.shadowOffset=NSSize(width:0,height:16);shadow.set()
 NSColor.white.withAlphaComponent(0.40).setFill();path.fill()
 NSGraphicsContext.restoreGraphicsState()
 NSGraphicsContext.saveGraphicsState();path.addClip();image(name,frame);NSGraphicsContext.restoreGraphicsState()
}
func canvas(_ w:Int,_ h:Int,_ file:String,_ draw:()->Void) {
 let bitmap=NSBitmapImageRep(bitmapDataPlanes:nil,pixelsWide:w,pixelsHigh:h,bitsPerSample:8,samplesPerPixel:4,hasAlpha:true,isPlanar:false,colorSpaceName:.deviceRGB,bytesPerRow:0,bitsPerPixel:0)!
 let graphics=NSGraphicsContext(bitmapImageRep:bitmap)!
 NSGraphicsContext.saveGraphicsState();NSGraphicsContext.current=graphics
 graphics.cgContext.translateBy(x:0,y:CGFloat(h));graphics.cgContext.scaleBy(x:1,y:-1)
 NSGraphicsContext.current=NSGraphicsContext(cgContext:graphics.cgContext,flipped:true)
 let bg=NSImage(contentsOf:root.appendingPathComponent("assets/frosted-background.png"))!
 let source=bg.size
 let scale=max(CGFloat(w)/source.width,CGFloat(h)/source.height)
 let crop=NSRect(x:(source.width-CGFloat(w)/scale)/2,y:(source.height-CGFloat(h)/scale)/2,width:CGFloat(w)/scale,height:CGFloat(h)/scale)
 bg.draw(in:rect(0,0,CGFloat(w),CGFloat(h)),from:crop,operation:.sourceOver,fraction:1,respectFlipped:true,hints:nil)
 draw()
 NSGraphicsContext.restoreGraphicsState()
 try! bitmap.representation(using:.png,properties:[:])!.write(to:root.appendingPathComponent(file))
}
func footer(_ page:String) {
 text("DiDa",80,1328,58,170,.regular,ink,"Great Vibes")
 text("macOS 桌面待办",690,1355,22,300,.regular,muted)
}
canvas(1080,1440,"xiaohongshu/01-cover.png") {
 text("给 Mac 桌面",80,100,70,920,.medium)
 text("放一片磨砂玻璃。",80,193,70,940,.medium)
 text("一份轻轻放在桌面上的待办清单",84,310,29,920,.regular,muted)
 panel("ui-zh.png",rect(235,430,610,706))
 text("写下今天。慢慢完成。",80,1207,33,900,.regular)
 footer("01")
}
canvas(1080,1440,"xiaohongshu/02-simple.png") {
 text("今天的事，",80,100,70,920,.medium)
 text("简单记下来。",80,193,70,920,.medium)
 text("分组、子任务、圆形勾选框",84,310,29,920,.regular,muted)
 panel("ui-purple.png",rect(190,423,700,811))
 footer("02")
}
canvas(1080,1440,"xiaohongshu/03-edit.png") {
 text("想到就写。",80,100,70,920,.medium)
 text("点开就改。",80,193,70,920,.medium)
 text("内容、分组、时间，都在底部这一栏",84,310,29,920,.regular,muted)
 panel("ui-composer.png",rect(190,423,700,811))
 footer("03")
}
canvas(1080,1440,"xiaohongshu/04-ball.png") {
 text("暂时收起来，",80,100,70,920,.medium)
 text("桌面就空一点。",80,193,70,920,.medium)
 text("⌘M 收起为悬浮球，点击回到清单",84,310,29,920,.regular,muted)
 image("ui-ball.png",rect(330,540,420,420))
 text("只留下一个轻轻的数字。",80,1110,34,920,.regular)
 text("DiDa  ·  macOS 桌面待办",80,1172,26,920,.regular,muted)
 footer("04")
}
canvas(1600,1000,"x/01-launch-en.png") {
 text("DiDa",90,80,116,550,.regular,ink,"Great Vibes")
 text("A quieter place\nfor today’s tasks.",90,283,66,810,.medium)
 text("Frosted glass. A simple list.\nRight on your Mac desktop.",94,490,32,730,.regular,muted)
 text("Built for macOS",94,850,24,700,.regular,muted)
 panel("ui-en.png",rect(970,126,535,619))
 text("github.com/Yohoia/DiDa-todo",970,855,23,600,.regular,muted)
}
canvas(1600,1000,"x/02-launch-zh.png") {
 text("DiDa",90,80,116,550,.regular,ink,"Great Vibes")
 text("把待办，\n轻轻放在桌面上。",90,283,66,830,.medium)
 text("磨砂质感 · 简约清单 · macOS",94,510,30,830,.regular,muted)
 text("写下今天。慢慢完成。",94,850,26,800,.regular,muted)
 panel("ui-zh.png",rect(970,126,535,619))
 text("github.com/Yohoia/DiDa-todo",970,855,23,600,.regular,muted)
}
print("Exported 4 portrait images and 2 landscape images.")
canvas(1280,1000,"preview.png") {
 text("DiDa · 社交发布素材",35,25,32,1100,.medium)
 let files=["01-cover.png","02-simple.png","03-edit.png","04-ball.png"]
 for (i,file) in files.enumerated() {
  let img=NSImage(contentsOf:root.appendingPathComponent("xiaohongshu/"+file))!
  img.draw(in:rect(35+CGFloat(i)*310,90,280,373),from:.zero,operation:.sourceOver,fraction:1,respectFlipped:true,hints:nil)
 }
 for (i,file) in ["01-launch-en.png","02-launch-zh.png"].enumerated() {
  let img=NSImage(contentsOf:root.appendingPathComponent("x/"+file))!
  img.draw(in:rect(35+CGFloat(i)*620,525,590,369),from:.zero,operation:.sourceOver,fraction:1,respectFlipped:true,hints:nil)
 }
 text("4 张小红书竖图 · 2 张 X 横图",35,935,25,1200,.regular,muted)
}
