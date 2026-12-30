package com.pccontrol.mobile;

final class PointerState {
 private boolean positioned;
 private double x,y;
 boolean place(double x,double y){
  if(Double.isNaN(x)||Double.isNaN(y)||x<0||x>1||y<0||y>1)return false;
  this.x=x;this.y=y;positioned=true;return true;
 }
 boolean positioned(){return positioned;}
 double x(){return x;} double y(){return y;}
 void clear(){positioned=false;}
 static String gesture(boolean precise,boolean moved,long duration){return precise?"move":moved?"drag":duration>500?"right_click":"click";}
}
