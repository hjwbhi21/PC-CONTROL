package com.pccontrol.mobile;

import org.json.*;
import java.util.*;

final class AppCatalogue {
 static final class Entry{final String id,label;Entry(String id,String label){this.id=id;this.label=label;}}
 static List<Entry> parse(JSONObject object){
  try{
   JSONArray a=object.getJSONArray("apps");if(a.length()>20)throw new IllegalArgumentException("Слишком большой каталог");
   ArrayList<Entry> entries=new ArrayList<>();HashSet<String> seen=new HashSet<>();
   for(int i=0;i<a.length();i++){
    JSONObject v=a.getJSONObject(i);
    if(v.length()!=2||!v.has("id")||!v.has("label"))throw new IllegalArgumentException("Некорректный каталог");
    String id=v.getString("id"),label=v.getString("label");
    if(!id.matches("[a-z0-9][a-z0-9_-]{0,31}")||!seen.add(id)||!label.equals(label.trim())||label.codePointCount(0,label.length())<1||label.codePointCount(0,label.length())>48)throw new IllegalArgumentException("Некорректный элемент каталога");
    for(int j=0;j<label.length();j++)if(Character.isISOControl(label.charAt(j)))throw new IllegalArgumentException("Некорректная подпись");
    entries.add(new Entry(id,label));
   }
   return Collections.unmodifiableList(entries);
  }catch(JSONException e){throw new IllegalArgumentException("Некорректный каталог",e);}
 }
}
