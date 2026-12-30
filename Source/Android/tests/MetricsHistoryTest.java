package com.pccontrol.mobile;
public class MetricsHistoryTest{
 static int n=0;static void check(boolean yes,String msg){n++;if(!yes)throw new AssertionError(msg);System.out.println("PASS "+msg);}
 public static void main(String[] args){MetricsHistory h=new MetricsHistory();
 check(!h.add(100,Double.NaN,1000,100),"invalid CPU not fabricated");
 check(!h.add(100,50,1000,1200),"invalid RAM rejected");
 check(h.add(100,25,1000,250)&&h.samples().get(0).ram==75,"physical RAM calculation");
 check(!h.add(99,20,1000,100),"nonmonotonic sample rejected");
 check(!h.add(100,20,1000,100),"duplicate sample rejected");
 check(h.add(30100,60,1000,500)&&h.samples().get(1).gap,"offline gap marked");
 for(int i=1;i<=80;i++)h.add(30100L+i*3000,70,1000,100);
 check(h.samples().size()<=60,"bounded history");
 check(h.samples().get(h.samples().size()-1).cpu==70,"latest sample retained");
 h.clear();check(h.samples().isEmpty(),"new session clear");
 check(MetricsHistory.percent(0,0)<0&&MetricsHistory.percent(1300,1000)==100,"commit gauge cap and unknown");
 System.out.println("CHECKS "+n);}
}
