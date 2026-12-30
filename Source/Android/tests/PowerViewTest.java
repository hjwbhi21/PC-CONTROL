package com.pccontrol.mobile;
public final class PowerViewTest{
 static int n=0;static void check(boolean yes,String message){n++;if(!yes)throw new AssertionError(message);System.out.println("PASS "+message);}
 public static void main(String[] args){
  PowerView p=PowerView.from("pending","shutdown",10000);check(p.show&&p.cancel&&p.label.contains("10 с"),"shutdown countdown visible");
  p=PowerView.from("pending","restart",9401);check(p.show&&p.cancel&&p.label.contains("10 с")&&p.label.startsWith("Перезагрузка"),"round up remaining time");
  p=PowerView.from("pending","shutdown",1);check(p.show&&p.label.endsWith("1 с"),"last tick still cancellable");
  p=PowerView.from("executing","shutdown",0);check(p.show&&!p.cancel,"no false cancel after execution begins");
  p=PowerView.from("cancelled","shutdown",0);check(!p.show&&!p.cancel&&p.label.contains("отменена"),"cancel confirmed");
  p=PowerView.from("sent","restart",0);check(!p.show&&!p.cancel&&p.label.contains("получила"),"sent not claimed as completed");
  p=PowerView.from("failed","shutdown",0);check(!p.show&&!p.cancel&&p.label.contains("не выполнила"),"failure explicit");
  p=PowerView.from("pending","shell",9999);check(!p.show&&!p.cancel,"unknown power action rejected");
  p=PowerView.from("nonsense","restart",1);check(!p.show&&!p.cancel,"unknown state rejected");
  p=PowerView.from("unknown","shutdown",0);check(p.show&&p.cancel&&p.label.contains("провер"),"lost reply exposes cancellation and status recovery");
  p=PowerView.from("unknown","restart",0);check(p.show&&p.cancel,"unknown restart blocks duplicate action");
  System.out.println("CHECKS "+n);
 }
}
