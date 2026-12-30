package com.pccontrol.mobile;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

final class MetricsHistory {
 static final int CAPACITY=60;
 static final long WINDOW_MS=180000;
 static final long GAP_MS=8000;
 static final class Sample{
  final long at;final double cpu,ram;final boolean gap;
  Sample(long at,double cpu,double ram,boolean gap){this.at=at;this.cpu=cpu;this.ram=ram;this.gap=gap;}
 }
 private final ArrayList<Sample> data=new ArrayList<>(CAPACITY);
 boolean add(long at,double cpu,long total,long free){
  if(Double.isNaN(cpu)||Double.isInfinite(cpu)||cpu<0||cpu>100||total<=0||free<0||free>total||at<0)return false;
  Sample last=data.isEmpty()?null:data.get(data.size()-1);
  if(last!=null&&at<=last.at)return false;
  data.add(new Sample(at,cpu,100.0*(total-free)/total,last!=null&&at-last.at>GAP_MS));
  while(data.size()>CAPACITY||(!data.isEmpty()&&at-data.get(0).at>WINDOW_MS))data.remove(0);
  return true;
 }
 List<Sample> samples(){return Collections.unmodifiableList(new ArrayList<>(data));}
 void clear(){data.clear();}
 static int percent(long used,long total){if(used<0||total<=0)return -1;return (int)Math.round(Math.min(100.0,100.0*used/total));}
}
