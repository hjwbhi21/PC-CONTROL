package com.pccontrol.mobile;

import java.util.ArrayDeque;

enum ScreenStream {
 ECO("eco","Экономия",640,480,500),
 SMOOTH("smooth","Плавность",960,720,200),
 DETAIL("detail","Чёткость",1280,720,333);
 final String id,label;
 final int maxW,maxH,interval;
 ScreenStream(String id,String label,int w,int h,int interval){this.id=id;this.label=label;maxW=w;maxH=h;this.interval=interval;}
 boolean accepts(int w,int h){return w>0&&h>0&&w<=maxW&&h<=maxH;}
 static final class Meter {
  private final ArrayDeque<Long> times=new ArrayDeque<>();
  private long latency;
  void reset(){times.clear();latency=0;}
  void record(long now,long elapsed){
   if(!times.isEmpty()&&(now<times.peekLast()||now-times.peekLast()>2500))reset();
   times.addLast(now);while(times.size()>1&&now-times.peekFirst()>2500)times.removeFirst();
   while(times.size()>24)times.removeFirst();latency=Math.max(0,elapsed);
  }
  double fps(){if(times.size()<2)return 0;long dt=times.peekLast()-times.peekFirst();return dt>0?(times.size()-1)*1000.0/dt:0;}
  long latency(){return latency;}
 }
}
