package com.pccontrol.mobile;

import java.net.*;
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import javax.net.ssl.*;
import org.json.*;

final class Api {
  static final class HttpError extends IOException {final int status;HttpError(int s,String msg){super(msg);status=s;}}
  private final String origin;
  private final SSLSocketFactory factory;
  private volatile String cookie="";
  Api(String address,String pin)throws GeneralSecurityException{
    String ip=Pairing.address(address);
    this.origin="https://"+ip+":8443";
    this.factory=Pairing.factory(ip,Pairing.fingerprint(pin));
  }
  JSONObject info()throws Exception{return json("info",null);}
  JSONObject health()throws Exception{return json("health",null);}
  JSONObject login(String code)throws Exception{return json("login",new JSONObject().put("code",Pairing.code(code)));}
  JSONObject apps()throws Exception{return json("apps",null);}
  JSONObject metrics()throws Exception{return json("metrics",null);}
  byte[] frame(ScreenStream profile)throws Exception{return request("frame?profile="+profile.id,null,3*1024*1024);}
  void logout()throws Exception{try{if(!cookie.isEmpty())json("logout",new JSONObject());}finally{cookie="";}}
  JSONObject confirm(String kind)throws Exception{return json("confirm",new JSONObject().put("kind",kind));}
  JSONObject action(JSONObject request)throws Exception{return json("action",request);}
  JSONObject powerStatus()throws Exception{return json("power",null);}
  JSONObject cancelPower()throws Exception{return json("cancel_power",new JSONObject());}
  private JSONObject json(String route,JSONObject body)throws Exception{return new JSONObject(new String(request(route,body,32*1024),StandardCharsets.UTF_8));}
  private byte[] request(String route,JSONObject body,int limit)throws Exception{
    if(!route.matches("info|health|apps|login|metrics|frame\\?profile=(eco|smooth|detail)|logout|confirm|action|power|cancel_power"))throw new IllegalArgumentException("Invalid route");
    if(!route.equals("login")&&!route.equals("info")&&cookie.isEmpty())throw new HttpError(401,"Сначала подключитесь");
    HttpsURLConnection c=(HttpsURLConnection)new URL(origin+"/api/"+route).openConnection(Proxy.NO_PROXY);
    try{
      c.setSSLSocketFactory(factory); // Per-connection only. Default hostname verifier is unchanged.
      c.setInstanceFollowRedirects(false);c.setConnectTimeout(4000);c.setReadTimeout(6000);c.setUseCaches(false);
      if(!cookie.isEmpty())c.setRequestProperty("Cookie",cookie);
      if(body!=null){
        c.setRequestMethod("POST");c.setDoOutput(true);c.setRequestProperty("Content-Type","application/json");
        c.setRequestProperty("Origin",origin);c.setRequestProperty("X-PC-Control","1");
        byte[] bytes=body.toString().getBytes(StandardCharsets.UTF_8);
        if(bytes.length>2048)throw new IOException("Слишком длинная команда");
        c.setFixedLengthStreamingMode(bytes.length);
        try(OutputStream o=c.getOutputStream()){o.write(bytes);}
      }
      int status=c.getResponseCode();
      if(status!=200){
        if(status==401)cookie="";
        String msg="Ошибка HTTP "+status;
        InputStream err=c.getErrorStream();if(err!=null){try{msg=new String(read(err,1024),StandardCharsets.UTF_8).trim();}catch(IOException ignored){}}
        throw new HttpError(status,msg);
      }
      if(route.equals("login")){
        String h=c.getHeaderField("Set-Cookie");
        if(h==null)throw new IOException("Сервер не выдал сеанс");
        String pair=h.split(";",2)[0];if(!pair.matches("pc_session=[0-9a-f]{64}"))throw new IOException("Неверный сеанс");
        cookie=pair;
      }
      if(route.startsWith("frame?profile=")){
        if(!String.valueOf(c.getContentType()).startsWith("image/jpeg"))throw new IOException("Неизвестный формат изображения");
        if(!route.substring("frame?profile=".length()).equals(c.getHeaderField("X-PC-Profile")))throw new IOException("Обнови PC-CONTROL.exe до версии 2.2");
      }
      return read(c.getInputStream(),limit);
    }finally{c.disconnect();}
  }
  private static byte[] read(InputStream in,int max)throws IOException{
    try(InputStream s=in; ByteArrayOutputStream out=new ByteArrayOutputStream()){
      byte[] buf=new byte[8192];int count,n=0;while((count=s.read(buf))!=-1){n+=count;if(n>max)throw new IOException("Слишком большой ответ");out.write(buf,0,count);}return out.toByteArray();
    }
  }
}
