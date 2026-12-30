package com.pccontrol.mobile;

final class PowerView {
  final boolean show,cancel;
  final String label;
  private PowerView(boolean show,boolean cancel,String label){this.show=show;this.cancel=cancel;this.label=label;}
  static PowerView from(String state,String kind,long remainingMs){
    if(!"shutdown".equals(kind)&&!"restart".equals(kind))return new PowerView(false,false,"");
    if("unknown".equals(state))return new PowerView(true,true,"Ответ не получен; проверяю состояние питания. Отмена доступна, пока команда ожидает.");
    if("pending".equals(state)){
      long seconds=Math.max(1,(Math.max(0,Math.min(10000L,remainingMs))+999)/1000);
      return new PowerView(true,true,("restart".equals(kind)?"Перезагрузка":"Выключение")+" через "+seconds+" с");
    }
    if("executing".equals(state))return new PowerView(true,false,"Команда выполняется…");
    if("cancelled".equals(state))return new PowerView(false,false,"Команда питания отменена");
    if("sent".equals(state))return new PowerView(false,false,"Windows получила штатную команду питания");
    if("failed".equals(state))return new PowerView(false,false,"Windows не выполнила команду питания");
    return new PowerView(false,false,"");
  }
}
