package com.pccontrol.mobile;
import java.io.*;
import java.net.*;
import java.security.cert.*;
import javax.net.ssl.*;
import java.nio.file.*;
public class TlsSmoke {
 public static void main(String[] args)throws Exception{
  X509Certificate c=(X509Certificate)CertificateFactory.getInstance("X.509").generateCertificate(Files.newInputStream(Paths.get(args[0])));
  String pin=Pairing.hash(c.getEncoded());
  HttpsURLConnection good=(HttpsURLConnection)new URL("https://127.0.0.1:18443/").openConnection(Proxy.NO_PROXY);
  good.setSSLSocketFactory(Pairing.factory("127.0.0.1",pin));good.setConnectTimeout(2000);good.setReadTimeout(2000);
  if(good.getResponseCode()!=200)throw new AssertionError("good TLS connection failed");good.disconnect();System.out.println("PASS exact TLS pin completes a real handshake");
  HttpsURLConnection bad=(HttpsURLConnection)new URL("https://127.0.0.1:18443/").openConnection(Proxy.NO_PROXY);
  bad.setSSLSocketFactory(Pairing.factory("127.0.0.1","0000000000000000000000000000000000000000000000000000000000000000"));bad.setConnectTimeout(2000);bad.setReadTimeout(2000);
  boolean rejected=false;try{bad.getResponseCode();}catch(SSLException expected){rejected=true;}finally{bad.disconnect();}
  if(!rejected)throw new AssertionError("wrong pin connected");System.out.println("PASS wrong TLS pin fails handshake");
 }
}
