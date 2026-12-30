package com.pccontrol.mobile;
public class ScreenStreamTest{
 static int n=0;static void check(boolean yes,String msg){n++;if(!yes)throw new AssertionError(msg);System.out.println("PASS "+msg);}
 public static void main(String[] args){
  check(ScreenStream.ECO.interval==500&&ScreenStream.ECO.maxW==640,"economy profile");
  check(ScreenStream.SMOOTH.interval==200&&ScreenStream.SMOOTH.maxW==960,"smooth profile");
  check(ScreenStream.DETAIL.interval==333&&ScreenStream.DETAIL.maxW==1280,"detail profile");
  check(ScreenStream.DETAIL.accepts(1280,720)&&!ScreenStream.DETAIL.accepts(1281,720)&&!ScreenStream.ECO.accepts(640,481),"strict frame size bounds");
  ScreenStream.Meter m=new ScreenStream.Meter();
  m.record(1000,70);check(m.fps()==0&&m.latency()==70,"one frame is not FPS");
  m.record(1200,80);m.record(1400,90);check(Math.abs(m.fps()-5.0)<0.001&&m.latency()==90,"receipt rate and real latest request");
  m.record(5000,700);check(m.fps()==0,"long gap resets sample");
  m.record(5500,100);check(Math.abs(m.fps()-2.0)<0.001,"slower receipt rate measured");
  m.reset();check(m.fps()==0&&m.latency()==0,"mode reset");
  System.out.println("CHECKS "+n);
 }
}
