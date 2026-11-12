import AppKit
import CoreText

let root=URL(fileURLWithPath:FileManager.default.currentDirectoryPath)
let base=root.appendingPathComponent("marketing/launch")
let frames=root.appendingPathComponent("build/marketing-video/frames")
CTFontManagerRegisterFontsForURL(root.appendingPathComponent("internal/app/assets/fonts/GreatVibes-Regular.ttf") as CFURL,.process,nil)
struct Meta:Decodable {let X:Double;let Y:Double;let Pointer:Bool;let Click:Bool;let Ball:Bool}
let meta=try JSONDecoder().decode([Meta].self,from:Data(contentsOf:frames.appendingPathComponent("timeline.json")))
let landscape=CommandLine.arguments.contains("--landscape")
let w=landscape ? 1600:1080,h=landscape ? 1000:1440
let output=base.appendingPathComponent(landscape ? "video/DiDa-demo-X.mp4":"video/DiDa-demo-xiaohongshu.mp4")
let process=Process();process.executableURL=URL(fileURLWithPath:"/opt/homebrew/bin/ffmpeg")
process.arguments=["-hide_banner","-loglevel","warning","-y","-f","rawvideo","-pixel_format","rgba","-video_size","\(w)x\(h)","-framerate","30","-i","pipe:0","-an","-c:v","libx264","-preset","fast","-crf","18","-pix_fmt","yuv420p","-movflags","+faststart",output.path]
let pipe=Pipe();process.standardInput=pipe;try process.run()
let bg=NSImage(contentsOf:base.appendingPathComponent("assets/frosted-background.png"))!
let ink=NSColor(calibratedRed:0.22,green:0.24,blue:0.25,alpha:1)
let muted=NSColor(calibratedRed:0.40,green:0.41,blue:0.40,alpha:1)
func text(_ str:String,_ x:CGFloat,_ y:CGFloat,_ size:CGFloat,_ width:CGFloat,_ color:NSColor=ink,_ art:Bool=false,_ alpha:CGFloat=1){
 let font=art ? (NSFont(name:"Great Vibes",size:size) ?? NSFont.systemFont(ofSize:size)) : NSFont.systemFont(ofSize:size,weight:.medium)
 let p=NSMutableParagraphStyle();p.lineSpacing=size*0.14
 (str as NSString).draw(in:NSRect(x:x,y:y,width:width,height:500),withAttributes:[.font:font,.foregroundColor:color.withAlphaComponent(alpha),.paragraphStyle:p])
}
func draw(_ img:NSImage,_ r:NSRect,_ alpha:CGFloat=1,_ round:Bool=true){
 NSGraphicsContext.saveGraphicsState()
 if round {
  let path=NSBezierPath(roundedRect:r,xRadius:r.width*24/380,yRadius:r.width*24/380)
  NSGraphicsContext.saveGraphicsState()
  let shadow=NSShadow();shadow.shadowColor=NSColor.black.withAlphaComponent(0.12*alpha);shadow.shadowBlurRadius=30;shadow.shadowOffset=NSSize(width:0,height:14);shadow.set()
  NSColor.white.withAlphaComponent(0.35*alpha).setFill();path.fill()
  NSGraphicsContext.restoreGraphicsState();path.addClip()
 }
 img.draw(in:r,from:.zero,operation:.sourceOver,fraction:alpha,respectFlipped:true,hints:[.interpolation:NSImageInterpolation.high])
 NSGraphicsContext.restoreGraphicsState()
}
func ease(_ x:Double)->CGFloat {let v=max(0,min(1,x));return CGFloat(v*v*(3-2*v))}
func mix(_ a:NSRect,_ b:NSRect,_ t:CGFloat)->NSRect {NSRect(x:a.minX+(b.minX-a.minX)*t,y:a.minY+(b.minY-a.minY)*t,width:a.width+(b.width-a.width)*t,height:a.height+(b.height-a.height)*t)}
let appRect=landscape ? NSRect(x:950,y:108,width:535,height:619.47):NSRect(x:190,y:420,width:700,height:810.53)
let ballRect=landscape ? NSRect(x:1070,y:310,width:295,height:295):NSRect(x:350,y:650,width:380,height:380)
let smallRect=NSRect(x:ballRect.midX-30,y:ballRect.midY-35,width:60,height:69.47)
let appBefore=NSImage(contentsOf:frames.appendingPathComponent("0269.png"))!
let ballEnd=NSImage(contentsOf:frames.appendingPathComponent("0365.png"))!
for i in 0..<450 {
 autoreleasepool {
  let bitmap=NSBitmapImageRep(bitmapDataPlanes:nil,pixelsWide:w,pixelsHigh:h,bitsPerSample:8,samplesPerPixel:4,hasAlpha:true,isPlanar:false,colorSpaceName:.deviceRGB,bitmapFormat:[],bytesPerRow:w*4,bitsPerPixel:32)!
  let graphics=NSGraphicsContext(bitmapImageRep:bitmap)!
  NSGraphicsContext.saveGraphicsState();NSGraphicsContext.current=graphics
  graphics.cgContext.translateBy(x:0,y:CGFloat(h));graphics.cgContext.scaleBy(x:1,y:-1)
  NSGraphicsContext.current=NSGraphicsContext(cgContext:graphics.cgContext,flipped:true)
  bg.draw(in:NSRect(x:0,y:0,width:w,height:h),from:.zero,operation:.sourceOver,fraction:1,respectFlipped:true,hints:nil)
  let time=Double(i)/30
  let headings=["给 Mac 桌面，\n放一片磨砂玻璃。","想到就写。","一件一件，\n慢慢完成。","暂时不用，\n轻轻收起。","DiDa\n把待办轻轻放在桌面上。"]
  let subs=["一份轻轻放在桌面上的待办清单","在底部记一条，回车保存","圆形勾选框，还有一点完成的仪式感","只留下一个会呼吸的数字","macOS 桌面待办"]
  let starts=[0.0,1.8,5.4,9.0,12.2]
  var section=0;for j in 0..<starts.count {if time>=starts[j]{section=j}}
  let intro=ease((time-starts[section])/0.35)
  let tx:CGFloat=landscape ? 90:80,ty:CGFloat=landscape ? 260:100
  let fs:CGFloat=landscape ? 59:65
  if landscape {text("DiDa",90,65,110,750,ink,true)}
  func heading(_ idx:Int,_ opacity:CGFloat){
   text(headings[idx],tx,ty,fs,landscape ? 825:950,ink,false,opacity)
   text(subs[idx],tx,landscape ? 475:300,landscape ? 27:28,landscape ? 780:950,muted,false,opacity)
  }
  if section>0&&intro<1{heading(section-1,1-intro)};heading(section,section==0 ? 1:intro)
  let current=NSImage(contentsOf:frames.appendingPathComponent(String(format:"%04d.png",i)))!
  if i>=270&&i<285 {
   let t=ease(Double(i-270)/14)
   draw(appBefore,mix(appRect,smallRect,t),1-t)
   draw(current,ballRect,t,false)
  } else if i>=366&&i<384 {
   let t=ease(Double(i-366)/17)
   draw(ballEnd,ballRect,1-t,false)
   draw(current,mix(smallRect,appRect,t),t)
  } else {draw(current,meta[i].Ball ? ballRect:appRect,1,!meta[i].Ball)}
  if meta[i].Pointer && !(270..<285).contains(i) && !(366..<384).contains(i) {
   let r=meta[i].Ball ? ballRect:appRect
   let logical:CGFloat=meta[i].Ball ? 58:380
   let px=r.minX+CGFloat(meta[i].X)*r.width/logical
   let py=r.minY+CGFloat(meta[i].Y)*r.width/logical
   if i==190||i==366 {
    let ring=NSBezierPath(ovalIn:NSRect(x:px-19,y:py-19,width:38,height:38));ink.withAlphaComponent(0.16).setFill();ring.fill()
   }
   let path=NSBezierPath();path.move(to:NSPoint(x:px,y:py));path.line(to:NSPoint(x:px+1,y:py+27));path.line(to:NSPoint(x:px+8,y:py+20));path.line(to:NSPoint(x:px+14,y:py+32));path.line(to:NSPoint(x:px+20,y:py+29));path.line(to:NSPoint(x:px+14,y:py+18));path.line(to:NSPoint(x:px+24,y:py+18));path.close()
   NSColor.white.setStroke();path.lineWidth=2.5;path.stroke();ink.setFill();path.fill()
  }
  if landscape {
   text("Frosted glass. A simple list.",90,800,28,800,muted)
   text("github.com/Yohoia/DiDa-todo",90,857,25,900,muted)
  }else{
   text("DiDa",80,1310,65,250,ink,true)
   text("写下今天。慢慢完成。",80,1260,29,900,muted)
   text("macOS 桌面待办",720,1350,23,300,muted)
  }
  NSGraphicsContext.restoreGraphicsState()
  pipe.fileHandleForWriting.write(Data(bytes:bitmap.bitmapData!,count:w*h*4))
  if [0,90,180,205,285,330,399,449].contains(i) {
   let file=String(format:landscape ? "video/x-frame-%03d.png":"video/frame-%03d.png",i)
   try! bitmap.representation(using:.png,properties:[:])!.write(to:base.appendingPathComponent(file))
  }
 }
 if i%90==0{print("Rendered \(i)/450")}
}
try pipe.fileHandleForWriting.close();process.waitUntilExit()
if process.terminationStatus != 0{fatalError("Video encoding failed")}
print(output.path)
