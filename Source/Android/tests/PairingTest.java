package com.pccontrol.mobile;
import java.nio.file.*;
import java.security.cert.*;
public final class PairingTest {
  static int checks=0;
  static void check(boolean ok,String msg){checks++;if(!ok)throw new AssertionError(msg);System.out.println("PASS "+msg);}
  static void rejects(Runnable x,String msg){boolean failed=false;try{x.run();}catch(IllegalArgumentException ex){failed=true;}check(failed,msg);}
  public static void main(String[] args)throws Exception{
    check(Pairing.address("192.168.0.199").equals("192.168.0.199"),"private LAN");
    check(Pairing.address("https://192.168.0.199:8443/").equals("192.168.0.199"),"copied URL");
    check(Pairing.address("10.2.3.4").equals("10.2.3.4"),"private 10/8");
    check(Pairing.address("172.31.22.1").equals("172.31.22.1"),"private 172/12");
    for(String ip:new String[]{"8.8.8.8","127.0.0.1","169.254.2.1","192.168.1.2.evil.org","http://192.168.1.2","192.168.1.256","192.168.1.2:443","https://192.168.1.2:8443/path","192.168.01.2","https://user@192.168.1.2:8443/"})rejects(()->Pairing.address(ip),"reject "+ip);
    String f="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";
    check(Pairing.fingerprint(f.toUpperCase()).equals(f),"normalize fingerprint");
    rejects(()->Pairing.fingerprint("abc"),"short fingerprint rejected");
    rejects(()->Pairing.fingerprint(f.substring(0,63)+"Z"),"non-hex fingerprint rejected");
    check(Pairing.code("FEDCBA9876543210").equals("fedcba9876543210"),"normalize one-use code");
    rejects(()->Pairing.code("123456"),"short code rejected");
    X509Certificate c=(X509Certificate)CertificateFactory.getInstance("X.509").generateCertificate(Files.newInputStream(Paths.get(args[0])));
    String pin=Pairing.hash(c.getEncoded());
    Pairing.checkCertificate(c,"192.168.0.199",pin);check(true,"exact valid certificate and IP accepted");
    boolean bad=false;try{Pairing.checkCertificate(c,"192.168.0.199",f);}catch(CertificateException e){bad=true;}check(bad,"wrong fingerprint rejected");
    bad=false;try{Pairing.checkCertificate(c,"192.168.0.198",pin);}catch(CertificateException e){bad=true;}check(bad,"wrong SAN IP rejected");
    System.out.println("CHECKS "+checks);
  }
}
