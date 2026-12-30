package com.pccontrol.mobile;
public class PointerStateTest{
 static int n=0;static void check(boolean yes,String msg){n++;if(!yes)throw new AssertionError(msg);System.out.println("PASS "+msg);}
 public static void main(String[] args){PointerState p=new PointerState();check(!p.positioned(),"no stale initial position");check(!p.place(-1,.5),"negative rejected");check(!p.place(Double.NaN,.5),"NaN rejected");check(p.place(.2,.8)&&p.positioned(),"valid point");check(p.x()==.2&&p.y()==.8,"normalized point retained");p.clear();check(!p.positioned(),"view reset clears pointer");check(PointerState.gesture(true,true,700).equals("move"),"precise mode cannot click on tap or drag");check(PointerState.gesture(false,true,700).equals("drag"),"direct drag");check(PointerState.gesture(false,false,501).equals("right_click"),"long press");check(PointerState.gesture(false,false,100).equals("click"),"normal tap");System.out.println("CHECKS "+n);}
}
