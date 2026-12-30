package com.pccontrol.mobile;
import org.json.*;
public class AppCatalogueTest{
 static int n=0;static void check(boolean yes,String msg){n++;if(!yes)throw new AssertionError(msg);System.out.println("PASS "+msg);}
 static void rejects(String s,String msg)throws Exception{boolean bad=false;try{AppCatalogue.parse(new JSONObject(s));}catch(IllegalArgumentException ex){bad=true;}check(bad,msg);}
 public static void main(String[] args)throws Exception{
  java.util.List<AppCatalogue.Entry> l=AppCatalogue.parse(new JSONObject("{\"apps\":[{\"id\":\"editor\",\"label\":\"Редактор\"}]}"));check(l.size()==1&&l.get(0).id.equals("editor")&&l.get(0).label.equals("Редактор"),"valid label/id");
  check(AppCatalogue.parse(new JSONObject("{\"apps\":[]}")).isEmpty(),"empty catalog");
  rejects("{\"apps\":[{\"id\":\"../cmd\",\"label\":\"bad\"}]}","bad id rejected");
  rejects("{\"apps\":[{\"id\":\"x\",\"label\":\"X\",\"exe\":\"bad\"}]}","path field rejected");
  rejects("{\"apps\":[{\"id\":\"x\",\"label\":\"X\"},{\"id\":\"x\",\"label\":\"Y\"}]}","duplicates rejected");
  rejects("{\"apps\":[{\"id\":\"x\",\"label\":\"X\\nY\"}]}","control characters rejected");
  System.out.println("CHECKS "+n);
 }
}
