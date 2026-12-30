package com.pccontrol.mobile;
import java.lang.reflect.Field;import java.nio.file.*;import org.json.*;import javax.net.ssl.*;
public class LocalApiSmoke{
 static int n=0;static void check(boolean yes,String msg){n++;if(!yes)throw new AssertionError(msg);System.out.println("PASS "+msg);}
 // Test-only injection of loopback; production Pairing.address() still rejects it.
 static Api client(String pin)throws Exception{
  Api a=new Api("192.168.1.5",pin);Field origin=Api.class.getDeclaredField("origin");origin.setAccessible(true);origin.set(a,"https://127.0.0.1:18443");
  Field factory=Api.class.getDeclaredField("factory");factory.setAccessible(true);factory.set(a,Pairing.factory("127.0.0.1",pin));return a;
 }
 public static void main(String[] args)throws Exception{
  String pin=new String(Files.readAllBytes(Paths.get(args[0]))).trim();
  boolean denied=false;try{client("0000000000000000000000000000000000000000000000000000000000000000").info();}catch(SSLException e){denied=true;}check(denied,"wrong pin blocked");
  Api a=client(pin);check(a.info().getInt("protocol")==1&&a.info().getString("version").equals("2.2"),"actual host protocol before login");
  a.login("0123456789abcdef");check(a.health().getBoolean("ok"),"exact cookie session usable");JSONObject m=a.metrics();check(m.getInt("battery")==77,"metrics");check(m.getLong("commitLimit")==32768000&&m.getLong("commitUsed")==8192000&&m.getInt("processCount")==130,"expanded commit metrics");check(m.getString("ac").equals("online")&&m.getBoolean("charging"),"charger status");
  JSONObject apps=a.apps();check(apps.getJSONArray("apps").getJSONObject(0).getString("id").equals("editor")&&!apps.toString().contains("exe"),"authorized catalog only labels and IDs");
  denied=false;try{a.action(new JSONObject().put("kind","launch_app").put("key","unknown"));}catch(Api.HttpError e){denied=e.status==403;}check(denied,"unregistered app blocked");
  byte[] image=a.frame(ScreenStream.ECO);check(image.length>4&&(image[0]&255)==255&&(image[1]&255)==216,"real JPEG frame");
  denied=false;try{a.frame(ScreenStream.SMOOTH);}catch(Api.HttpError e){denied=e.status==429;}check(denied,"server rate limit");
  Thread.sleep(520);check(a.frame(ScreenStream.DETAIL).length>4,"profile switch");
  a.action(new JSONObject().put("kind","click").put("x",0.5).put("y",0.5));check(true,"fake click accepted");
  a.action(new JSONObject().put("kind","shortcut").put("key","Ctrl+C"));check(true,"fake shortcut accepted");
  a.action(new JSONObject().put("kind","double_click").put("x",0.5).put("y",0.5));check(true,"fake double click accepted");
  denied=false;try{a.action(new JSONObject().put("kind","shortcut").put("key","Win+R"));}catch(Api.HttpError e){denied=e.status==400;}check(denied,"unapproved shortcut blocked");
  a.action(new JSONObject().put("kind","launch_app").put("key","editor"));check(true,"approved app routed");
  String token=a.confirm("shutdown").getString("token");JSONObject q=a.action(new JSONObject().put("kind","shutdown").put("confirm",token));check(q.getString("state").equals("pending"),"power pending not sent");
  check(a.cancelPower().getString("state").equals("cancelled"),"power cancelled");Thread.sleep(1000);check(a.powerStatus().getString("state").equals("cancelled"),"cancel survives deadline");
  String restartToken=a.confirm("restart").getString("token");
  boolean lost=false;try{a.action(new JSONObject().put("kind","restart").put("confirm",restartToken));}catch(java.io.IOException e){lost=true;}check(lost,"injected network loss after accepted restart");
  JSONObject recovered=a.powerStatus();check(recovered.getString("state").equals("pending")&&recovered.getString("kind").equals("restart"),"read-only status recovers accepted operation without resend");
  check(a.cancelPower().getString("state").equals("cancelled"),"lost reply operation can be cancelled");
  Thread.sleep(1000);check(a.powerStatus().getString("state").equals("cancelled"),"lost response did not cause duplicate power");
  a.logout();denied=false;try{a.health();}catch(Api.HttpError e){denied=e.status==401;}check(denied,"client disconnect blocks input");
  System.out.println("CHECKS "+n);
 }
}
