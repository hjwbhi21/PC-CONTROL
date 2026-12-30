package com.pccontrol.mobile;

import java.nio.charset.StandardCharsets;
import java.security.*;
import java.security.cert.*;
import java.util.*;
import javax.net.ssl.*;

final class Pairing {
  private Pairing(){}
  static String address(String raw){
    String s=raw.trim();
    if(s.startsWith("https://")){
      if(s.endsWith("/"))s=s.substring(0,s.length()-1);
      if(!s.endsWith(":8443"))throw new IllegalArgumentException("Адрес должен быть HTTPS на порту 8443");
      s=s.substring(8,s.length()-5);
    }
    if(!s.matches("(0|[1-9][0-9]{0,2})(\\.(0|[1-9][0-9]{0,2})){3}"))throw new IllegalArgumentException("Введите локальный IPv4-адрес");
    String[] p=s.split("\\.");int[] n=new int[4];for(int i=0;i<4;i++){n[i]=Integer.parseInt(p[i]);if(n[i]>255)throw new IllegalArgumentException("Неверный IPv4");}
    if(!(n[0]==10||(n[0]==172&&n[1]>=16&&n[1]<=31)||(n[0]==192&&n[1]==168)))throw new IllegalArgumentException("Только частная домашняя сеть");
    return s;
  }
  static String fingerprint(String raw){String s=raw.replace(":","").replaceAll("\\s","").toLowerCase(Locale.ROOT);if(!s.matches("[0-9a-f]{64}"))throw new IllegalArgumentException("Нужны все 64 символа SHA-256");return s;}
  static String code(String raw){String s=raw.trim().toLowerCase(Locale.ROOT);if(!s.matches("[0-9a-f]{16}"))throw new IllegalArgumentException("Нужны 16 символов одноразового кода");return s;}
  static final class Fields {
    final String ip,pin,code;
    Fields(String ip,String pin,String code){this.ip=ip;this.pin=pin;this.code=code;}
  }
  static Fields parsePayload(String raw){
    if(raw==null||raw.length()>110)throw new IllegalArgumentException("Неверный QR-код PC CONTROL");
    String[] p=raw.split("\\|",-1);
    if(p.length!=4||!p[0].equals("PCC1")||!p[2].matches("[0-9a-f]{64}")||!p[3].matches("[0-9a-f]{16}"))throw new IllegalArgumentException("Неверный QR-код PC CONTROL");
    String ip=address(p[1]);if(!ip.equals(p[1]))throw new IllegalArgumentException("В QR нужен локальный IPv4");
    return new Fields(ip,fingerprint(p[2]),code(p[3]));
  }
  static String hash(byte[] bytes)throws GeneralSecurityException{byte[] h=MessageDigest.getInstance("SHA-256").digest(bytes);StringBuilder b=new StringBuilder();for(byte x:h)b.append(String.format(Locale.ROOT,"%02x",x&255));return b.toString();}
  static void checkCertificate(X509Certificate certificate,String ip,String pin)throws CertificateException{
    try{
      certificate.checkValidity();
      String actual=hash(certificate.getEncoded());
      if(!MessageDigest.isEqual(actual.getBytes(StandardCharsets.US_ASCII),pin.getBytes(StandardCharsets.US_ASCII)))throw new CertificateException("Отпечаток не совпадает. Соединение отклонено.");
      boolean found=false;Collection<List<?>> sans=certificate.getSubjectAlternativeNames();if(sans!=null)for(List<?> a:sans){if(a.size()>=2&&Integer.valueOf(7).equals(a.get(0))&&ip.equals(a.get(1)))found=true;}
      if(!found)throw new CertificateException("Адрес сертификата не совпадает");
      certificate.verify(certificate.getPublicKey());
    }catch(GeneralSecurityException ex){if(ex instanceof CertificateException)throw (CertificateException)ex;throw new CertificateException("Сертификат не прошёл проверку",ex);}
  }
  static SSLSocketFactory factory(final String ip,final String pin)throws GeneralSecurityException{
    X509TrustManager trust=new X509TrustManager(){
      public X509Certificate[] getAcceptedIssuers(){return new X509Certificate[0];}
      public void checkClientTrusted(X509Certificate[] c,String a)throws CertificateException{throw new CertificateException("Client certificates not accepted");}
      public void checkServerTrusted(X509Certificate[] c,String a)throws CertificateException{if(c==null||c.length!=1)throw new CertificateException("Unexpected certificate chain");checkCertificate(c[0],ip,pin);}
    };
    SSLContext context=SSLContext.getInstance("TLS");context.init(null,new TrustManager[]{trust},new SecureRandom());return context.getSocketFactory();
  }
}
