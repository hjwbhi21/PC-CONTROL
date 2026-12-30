package com.pccontrol.mobile;

import android.app.*;
import android.os.*;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.content.res.ColorStateList;
import android.text.InputType;
import android.view.*;
import android.view.inputmethod.InputMethodManager;
import android.content.Context;
import android.content.Intent;
import android.widget.*;
import org.json.*;
import java.util.concurrent.*;
import java.util.Locale;

public final class MainActivity extends Activity {
  private final int BG=0xff08121b, PANEL=0xff142636, STROKE=0xff28465c, INK=0xffe8f4f6, MINT=0xff76f6d2, SOFT=0xffa7bacb, WARN=0xffffb5a6;
  private final Handler ui=new Handler(Looper.getMainLooper());
  private final ExecutorService worker=Executors.newSingleThreadExecutor();
  private final ExecutorService powerWorker=Executors.newFixedThreadPool(2);
  private boolean powerPending=false,powerSending=false,powerPollBusy=false;
  private long nextPower=0;
  private int powerEpoch=0;
  private JSONObject lastPower;
  private LinearLayout powerBanner;
  private TextView powerText;
  private Button powerCancel;
  private volatile Api api;
  private volatile LinkState link=new LinkState();
  private long nextHealth=0;
  private TextView linkBanner;
  private String hostVersion="";
  private boolean connecting=false,screen=false,busy=false;
  private volatile boolean resumed=false;
  private final java.util.concurrent.atomic.AtomicInteger pendingActions=new java.util.concurrent.atomic.AtomicInteger();
  private volatile int generation=0;
  private long nextMetrics=0,nextFrame=0;
  private ScreenStream stream=ScreenStream.ECO;
  private int streamEpoch=0;
  private final ScreenStream.Meter streamMeter=new ScreenStream.Meter();
  private TextView streamLabel;
  private LinearLayout root,body,section;
  private TextView status,cpu,ram,disk,battery,uptime,frameStatus;
  private ProgressBar cpuMeter,ramMeter,diskMeter,commitMeter;
  private TextView commitText,processText,chargeText;
  private final MetricsHistory history=new MetricsHistory();
  private HistoryChart historyChart;
  private LinearLayout customApps;
  private java.util.List<AppCatalogue.Entry> appEntries=java.util.Collections.emptyList();
  private boolean catalogLoaded=false,catalogLoading=false;
  private ImageView image;
  private EditText addr,pin,code,typed;
  private Bitmap latest;
  private float startX,startY;
  private long startAt;
  private boolean touching=false,precisePointer=false;
  private final PointerState pointer=new PointerState();
  private Button pointerToggle;
  private final Runnable ticker=new Runnable(){public void run(){if(resumed&&api!=null){if(powerPending&&!powerPollBusy&&SystemClock.elapsedRealtime()>=nextPower)pollPower();if(!busy){if(!link.canSend()){if(SystemClock.elapsedRealtime()>=nextHealth)pollHealth();}else if(screen){if(SystemClock.elapsedRealtime()>=nextFrame)pollFrame();}else if(SystemClock.elapsedRealtime()>=nextMetrics)pollMetrics();}}ui.postDelayed(this,50);}};
  @Override public void onCreate(Bundle b){super.onCreate(b);getWindow().setStatusBarColor(BG);getWindow().setNavigationBarColor(BG);showPair();ui.post(ticker);}
  @Override protected void onResume(){super.onResume();resumed=true;if(api!=null){link.lost();nextHealth=0;refreshLink();}}
  @Override protected void onPause(){resumed=false;link.lost();pointer.clear();streamMeter.reset();streamEpoch++;if(screen&&image!=null){image.setImageDrawable(null);if(latest!=null){latest.recycle();latest=null;}touching=false;}super.onPause();}
  @Override protected void onDestroy(){ui.removeCallbacksAndMessages(null);clearBitmap();generation++;worker.shutdownNow();powerWorker.shutdownNow();super.onDestroy();}
  @Override public void onBackPressed(){if(api!=null||connecting)disconnect();else super.onBackPressed();}
  private int dp(float x){return Math.round(x*getResources().getDisplayMetrics().density);}
  private GradientDrawable box(int color,int border){GradientDrawable d=new GradientDrawable();d.setColor(color);d.setCornerRadius(dp(14));if(border!=0)d.setStroke(dp(1),border);return d;}
  private LinearLayout vertical(){LinearLayout l=new LinearLayout(this);l.setOrientation(LinearLayout.VERTICAL);return l;}
  private TextView text(String s,int size,int color){TextView t=new TextView(this);t.setText(s);t.setTextSize(size);t.setTextColor(color);t.setLineSpacing(dp(2),1);return t;}
  private void gap(LinearLayout l,int n){View v=new View(this);l.addView(v,new LinearLayout.LayoutParams(1,dp(n)));}
  private Button button(String s,Runnable action,boolean primary){Button b=new Button(this);b.setText(s);b.setAllCaps(false);b.setTextColor(primary?BG:INK);b.setTextSize(14);b.setBackground(box(primary?MINT:PANEL,primary?0:STROKE));b.setMinHeight(dp(48));b.setOnClickListener(v->action.run());return b;}
  private void full(LinearLayout l,View v){LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(-1,-2);p.setMargins(0,dp(5),0,dp(5));l.addView(v,p);}
  private void row(LinearLayout l,View a,View b){LinearLayout r=new LinearLayout(this);r.setOrientation(LinearLayout.HORIZONTAL);LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(0,-2,1);p.setMargins(0,dp(4),dp(4),dp(4));LinearLayout.LayoutParams q=new LinearLayout.LayoutParams(0,-2,1);q.setMargins(dp(4),dp(4),0,dp(4));r.addView(a,p);r.addView(b,q);full(l,r);}
  private EditText input(String hint,boolean secret){EditText e=new EditText(this);e.setHint(hint);e.setHintTextColor(SOFT);e.setTextColor(INK);e.setTextSize(15);e.setSingleLine(true);e.setInputType(InputType.TYPE_CLASS_TEXT|(secret?InputType.TYPE_TEXT_VARIATION_PASSWORD:InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS));e.setBackground(box(PANEL,STROKE));e.setPadding(dp(13),dp(12),dp(13),dp(12));e.setSelectAllOnFocus(false);e.setSaveEnabled(false);return e;}
  private void layout(String subtitle){
    root=vertical();root.setBackgroundColor(BG);
    root.setOnApplyWindowInsetsListener((v,i)->{v.setPadding(i.getSystemWindowInsetLeft(),i.getSystemWindowInsetTop(),i.getSystemWindowInsetRight(),i.getSystemWindowInsetBottom());return i;});
    ScrollView sv=new ScrollView(this);sv.setFillViewport(true);root.addView(sv,new LinearLayout.LayoutParams(-1,0,1));
    body=vertical();body.setPadding(dp(18),dp(16),dp(18),dp(20));sv.addView(body,new ScrollView.LayoutParams(-1,-2));
    TextView title=text("◉  PC CONTROL",22,MINT);title.setTypeface(null,Typeface.BOLD);full(body,title);full(body,text(subtitle,13,SOFT));gap(body,6);setContentView(root);root.requestApplyInsets();
  }
  private void showPair(){
    screen=false;getWindow().clearFlags(WindowManager.LayoutParams.FLAG_SECURE);layout("Без подписок  •  Только домашняя сеть");
    TextView title=text("Твой ноутбук.\nПод рукой.",32,INK);title.setTypeface(null,Typeface.BOLD);full(body,title);
    full(body,text("Открой PC-CONTROL.exe на ноутбуке и выбери домашнюю сеть. Отсканируй QR-код или используй ручной ввод. Без точного отпечатка подключение невозможно.",15,SOFT));
    full(body,button("СКАНИРОВАТЬ QR-КОД",()->{if(!connecting&&api==null)startActivityForResult(new Intent(this,ScanActivity.class),12);},true));
    full(body,text("ИЛИ ВВЕДИ ВРУЧНУЮ",12,SOFT));
    addr=input("IP или https://…:8443/",false);pin=input("Отпечаток SHA-256 (64 символа)",false);code=input("Одноразовый код (16 символов)",true);
    full(body,text("01  Адрес ноутбука",12,MINT));full(body,addr);full(body,text("02  Отпечаток сертификата",12,MINT));full(body,pin);full(body,text("03  Код подключения",12,MINT));full(body,code);
    Button connect=button("ПОДКЛЮЧИТЬСЯ",()->connect(),true);full(body,connect);
    status=text("",13,WARN);full(body,status);gap(body,12);full(body,text("Приложение сверяет полный SHA-256 и адрес сертификата. Не отключай защиту Windows и не открывай порты в интернет.",13,SOFT));
  }
  @Override protected void onActivityResult(int request,int result,Intent data){
    super.onActivityResult(request,result,data);
    if(request!=12||result!=RESULT_OK||data==null||api!=null||connecting)return;
    try{
      Pairing.Fields f=Pairing.parsePayload(data.getStringExtra(ScanActivity.PAYLOAD));addr.setText(f.ip);pin.setText(f.pin);code.setText(f.code);
      say("QR-код прочитан. Нажми «Подключиться», если это твой ноутбук.");
    }catch(IllegalArgumentException e){say("Неверный QR-код");}
  }
  private void connect(){
    if(connecting||api!=null)return;
    final String ip,fp,pair;
    try{ip=Pairing.address(addr.getText().toString());fp=Pairing.fingerprint(pin.getText().toString());pair=Pairing.code(code.getText().toString());}catch(Exception e){say(e.getMessage());return;}
    connecting=true;final int g=++generation;say("Проверяю сертификат и код…");
    worker.execute(()->{try{
      Api a=new Api(ip,fp);JSONObject info;try{info=a.info();}catch(Api.HttpError e){if(e.status==401||e.status==404)throw new IllegalArgumentException("Обнови PC-CONTROL.exe до версии 2.2");throw e;}if(info.optInt("protocol")!=1||!"2.2".equals(info.optString("version")))throw new IllegalArgumentException("Обнови PC-CONTROL.exe до версии 2.2");a.login(pair);
      ui.post(()->{if(g!=generation){if(!worker.isShutdown())worker.execute(()->{try{a.logout();}catch(Exception ignored){}});return;}connecting=false;api=a;history.clear();catalogLoaded=false;catalogLoading=false;appEntries=java.util.Collections.emptyList();link=new LinkState();link.healthy();hostVersion=info.optString("version");code.setText("");pin.setText("");showDashboard();});
    }catch(Exception e){ui.post(()->{if(g==generation){connecting=false;say(error(e));}});}});
  }
  private void showDashboard(){
    layout("TLS с проверенным сертификатом  •  PC "+hostVersion);
    linkBanner=text("",14,MINT);full(body,linkBanner);refreshLink();
    row(body,button("ПУЛЬТ",()->showPanel(),!screen),button("ЭКРАН",()->showRemote(),screen));
    full(body,button("Отключиться",()->disconnect(),false));
    powerBanner=vertical();powerBanner.setPadding(dp(12),dp(10),dp(12),dp(10));powerBanner.setBackground(box(0xff40252a,0xffb56a69));
    powerText=text("",16,WARN);full(powerBanner,powerText);powerCancel=button("ОТМЕНИТЬ ВЫКЛЮЧЕНИЕ / ПЕРЕЗАГРУЗКУ",()->cancelPower(),false);full(powerBanner,powerCancel);full(body,powerBanner);
    powerBanner.setVisibility(View.GONE);if(lastPower!=null&&powerPending)renderPower(lastPower);
    section=vertical();body.addView(section,new LinearLayout.LayoutParams(-1,-2));
    status=text("",13,WARN);full(body,status);
    if(screen)remoteContents();else panelContents();
  }
  private void showPanel(){screen=false;streamEpoch++;streamMeter.reset();clearBitmap();getWindow().clearFlags(WindowManager.LayoutParams.FLAG_SECURE);showDashboard();nextMetrics=0;}
  private void showRemote(){clearBitmap();streamEpoch++;streamMeter.reset();nextFrame=0;screen=true;getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);showDashboard();}
  private LinearLayout card(String label){LinearLayout l=vertical();l.setBackground(box(PANEL,STROKE));l.setPadding(dp(12),dp(12),dp(12),dp(12));full(l,text(label,11,SOFT));return l;}
  private ProgressBar meter(){ProgressBar p=new ProgressBar(this,null,android.R.attr.progressBarStyleHorizontal);p.setMax(100);p.setProgressTintList(ColorStateList.valueOf(MINT));return p;}
  private void panelContents(){
    LinearLayout c=card("ПРОЦЕССОР"),r=card("ПАМЯТЬ"),d=card("СИСТЕМНЫЙ ДИСК"),b=card("БАТАРЕЯ");
    cpu=text("—",25,INK);cpuMeter=meter();full(c,cpu);full(c,cpuMeter);
    ram=text("—",19,INK);ramMeter=meter();full(r,ram);full(r,ramMeter);
    disk=text("—",19,INK);diskMeter=meter();full(d,disk);full(d,diskMeter);
    battery=text("—",25,INK);uptime=text("—",12,SOFT);chargeText=text("—",12,SOFT);full(b,battery);full(b,chargeText);full(b,uptime);
    row(section,c,r);row(section,d,b);
    LinearLayout cm=card("ВИРТУАЛЬНАЯ ПАМЯТЬ · COMMIT");commitText=text("—",19,INK);commitMeter=meter();processText=text("—",13,SOFT);full(cm,commitText);full(cm,commitMeter);full(cm,processText);full(section,cm);
    LinearLayout graph=card("ПОСЛЕДНИЕ 3 МИНУТЫ · CPU / ОЗУ");historyChart=new HistoryChart(this);graph.addView(historyChart,new LinearLayout.LayoutParams(-1,dp(150)));full(graph,text("Мятный: CPU   •   Голубой: ОЗУ   •   Пробел: нет замера",11,SOFT));full(section,graph);
    gap(section,12);full(section,text("БЫСТРЫЕ ДЕЙСТВИЯ",14,MINT));
    row(section,act("− Громкость","volume_down"),act("+ Громкость","volume_up"));
    row(section,act("Без звука","mute"),act("Пауза / пуск","play_pause"));
    row(section,act("Блокнот","notepad"),act("Калькулятор","calculator"));
    row(section,act("Проводник","explorer"),act("Блокировка","lock"));
    gap(section,8);full(section,text("МОИ ПРИЛОЖЕНИЯ",14,MINT));
    customApps=vertical();full(section,customApps);renderApps();full(section,button("Обновить список",()->refreshApps(),false));
    if(!catalogLoaded&&!catalogLoading)refreshApps();
    gap(section,10);full(section,text("ПИТАНИЕ",14,WARN));
    row(section,button("Выключить",()->power("shutdown","Выключить ноутбук?"),false),button("Перезагрузить",()->power("restart","Перезагрузить ноутбук?"),false));
    full(section,text("При выключении и перезагрузке есть 10 секунд на отмену. Включение выключенного ПК пока не поддерживается.",12,SOFT));
  }
  private void renderApps(){
    if(customApps==null||screen)return;customApps.removeAllViews();
    if(appEntries.isEmpty()){full(customApps,text(catalogLoading?"Читаю каталог…":catalogLoaded?"Список пуст. На ноутбуке добавь разрешённые программы в apps.json рядом с EXE и перезапусти PC CONTROL.":"Каталог пока недоступен. Нажми обновить.",13,SOFT));return;}
    for(AppCatalogue.Entry e:appEntries)full(customApps,button(e.label,()->send(obj("kind","launch_app","key",e.id)),false));
  }
  private void refreshApps(){
    final Api a=api;final int g=generation;if(a==null||catalogLoading||!link.canSend())return;
    catalogLoading=true;renderApps();
    worker.execute(()->{try{
        if(!active(a,g))return;
        java.util.List<AppCatalogue.Entry> list=AppCatalogue.parse(a.apps());
        ui.post(()->{if(g==generation){appEntries=list;catalogLoaded=true;}});
      }catch(Exception e){transportLost(g,e);ui.post(()->report(g,e));}
      finally{ui.post(()->{if(g==generation){catalogLoading=false;renderApps();}});}
    });
  }
  private Button act(String label,String kind){return button(label,()->send(obj("kind",kind)),false);}
  private Button key(String label,String k){return button(label,()->send(obj("kind","key","key",k)),false);}
  private Button shortcut(String label,String k){return button(label,()->send(obj("kind","shortcut","key",k)),false);}
  private void togglePointer(){precisePointer=!precisePointer;pointer.clear();if(pointerToggle!=null)pointerToggle.setText(precisePointer?"Указатель: ВКЛ • касание двигает":"Указатель: ВЫКЛ • касание кликает");if(image!=null)image.invalidate();}
  private void pointerClick(String kind){if(!screen||latest==null||!pointer.positioned()){say("Сначала укажи место на экране");return;}send(obj("kind",kind,"x",pointer.x(),"y",pointer.y()));}
  private final class PointerImage extends ImageView{
    private final Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);
    PointerImage(Context c){super(c);}
    @Override protected void onDraw(Canvas c){super.onDraw(c);if(!precisePointer||!pointer.positioned()||latest==null)return;
      float scale=Math.min(getWidth()/(float)latest.getWidth(),getHeight()/(float)latest.getHeight());float dw=latest.getWidth()*scale,dh=latest.getHeight()*scale;
      float x=(getWidth()-dw)/2+(float)pointer.x()*dw,y=(getHeight()-dh)/2+(float)pointer.y()*dh;
      p.setStyle(Paint.Style.STROKE);p.setStrokeWidth(dp(2));p.setColor(0xff76f6d2);c.drawCircle(x,y,dp(9),p);c.drawLine(x-dp(13),y,x+dp(13),y,p);c.drawLine(x,y-dp(13),x,y+dp(13),p);
    }
  }
  private void remoteContents(){
    full(section,text("Тап — левый щелчок, долгое касание — правый, жест — перетаскивание. Экран блокировки и UAC недоступны.",13,SOFT));
    streamLabel=text("",13,MINT);full(section,streamLabel);
    row(section,button("Экономия · 2 FPS",()->chooseStream(ScreenStream.ECO),stream==ScreenStream.ECO),button("Плавность · до 5 FPS",()->chooseStream(ScreenStream.SMOOTH),stream==ScreenStream.SMOOTH));
    full(section,button("Чёткость · до 3 FPS",()->chooseStream(ScreenStream.DETAIL),stream==ScreenStream.DETAIL));
    updateStreamLabel();
    image=new PointerImage(this);image.setBackground(box(0xff05090b,STROKE));image.setAdjustViewBounds(true);image.setMinimumHeight(dp(100));image.setScaleType(ImageView.ScaleType.FIT_CENTER);full(section,image);image.setOnTouchListener((v,e)->touch(e));
    frameStatus=text("Ожидаю кадр…",12,SOFT);full(section,frameStatus);
    pointerToggle=button(precisePointer?"Указатель: ВКЛ • касание двигает":"Указатель: ВЫКЛ • касание кликает",()->togglePointer(),false);full(section,pointerToggle);
    row(section,button("Левый клик",()->pointerClick("click"),false),button("Правый клик",()->pointerClick("right_click"),false));
    full(section,button("Двойной щелчок",()->pointerClick("double_click"),false));
    gap(section,8);full(section,text("КЛАВИАТУРА",14,MINT));
    row(section,key("←","Left"),key("↑","Up"));row(section,key("↓","Down"),key("→","Right"));
    row(section,key("Enter","Enter"),key("⌫","Backspace"));row(section,key("Esc","Escape"),key("Tab","Tab"));
    row(section,key("Home","Home"),key("End","End"));
    row(section,key("Page Up","PageUp"),key("Page Down","PageDown"));
    row(section,key("Delete","Delete"),key("Пробел","Space"));
    row(section,key("F2 · переимен.","F2"),key("F5 · обновить","F5"));
    row(section,act("Прокрутка ↑","scroll_up"),act("Прокрутка ↓","scroll_down"));
    gap(section,6);full(section,text("СОЧЕТАНИЯ КЛАВИШ WINDOWS",12,MINT));
    row(section,shortcut("Копировать","Ctrl+C"),shortcut("Вставить","Ctrl+V"));
    row(section,shortcut("Вырезать","Ctrl+X"),shortcut("Выделить всё","Ctrl+A"));
    row(section,shortcut("Отменить","Ctrl+Z"),shortcut("Повторить","Ctrl+Y"));
    row(section,shortcut("Поиск","Ctrl+F"),shortcut("Сохранить","Ctrl+S"));
    row(section,shortcut("Окна · Alt+Tab","Alt+Tab"),shortcut("Рабочий стол","Win+D"));
    full(section,shortcut("Проводник · Win+E","Win+E"));
    typed=input("Текст на ноутбук",false);typed.setFilters(new android.text.InputFilter[]{new android.text.InputFilter.LengthFilter(128)});full(section,typed);
    full(section,button("Ввести текст",()->{String s=typed.getText().toString();if(!s.isEmpty()){send(obj("kind","text","text",s));typed.setText("");((InputMethodManager)getSystemService(Context.INPUT_METHOD_SERVICE)).hideSoftInputFromWindow(typed.getWindowToken(),0);}},true));
  }
  private boolean touch(MotionEvent e){
    if(latest==null||api==null)return true;
    float w=image.getWidth(),h=image.getHeight();float scale=Math.min(w/latest.getWidth(),h/latest.getHeight());if(scale<=0)return true;
    float dw=latest.getWidth()*scale,dh=latest.getHeight()*scale,ox=(w-dw)/2,oy=(h-dh)/2;
    float x=Math.max(0,Math.min(1,(e.getX()-ox)/dw)),y=Math.max(0,Math.min(1,(e.getY()-oy)/dh));
    if(e.getActionMasked()==MotionEvent.ACTION_DOWN){
      if(e.getX()<ox||e.getX()>ox+dw||e.getY()<oy||e.getY()>oy+dh)return true;
      touching=true;startX=x;startY=y;startAt=SystemClock.elapsedRealtime();image.getParent().requestDisallowInterceptTouchEvent(true);return true;
    }
    if(e.getActionMasked()==MotionEvent.ACTION_CANCEL){touching=false;return true;}
    if(e.getActionMasked()==MotionEvent.ACTION_UP&&touching){
      touching=false;image.getParent().requestDisallowInterceptTouchEvent(false);boolean moved=Math.hypot((x-startX)*dw,(y-startY)*dh)>dp(8);
      pointer.place(x,y);image.invalidate();
      send(obj("kind",PointerState.gesture(precisePointer,moved,SystemClock.elapsedRealtime()-startAt),"x",x,"y",y,"startX",startX,"startY",startY));return true;
    }
    return true;
  }
  private void power(String kind,String title){
    if(!link.canSend()){say("Нет связи. Команда не отправлена.");return;}
    if(powerPending||powerSending){say("Команда питания уже ожидает");return;}
    new AlertDialog.Builder(this).setTitle(title).setMessage("Сохрани открытые документы. После подтверждения есть 10 секунд на отмену. Windows не будет принудительно закрывать приложения.")
      .setNegativeButton("Отмена",null).setPositiveButton("Подтвердить",(d,w)->{
        final Api a=api;final int g=generation;if(a==null||powerPending||powerSending)return;powerSending=true;
        final int epoch=++powerEpoch;final long stamp=link.stamp(),queued=SystemClock.elapsedRealtime();
        powerWorker.execute(()->{boolean submitted=false;try{
          if(!active(a,g)||!link.canSend(stamp,queued,SystemClock.elapsedRealtime()))return;
          String token=a.confirm(kind).getString("token");if(!active(a,g)||!link.canSend(stamp,queued,SystemClock.elapsedRealtime())){ui.post(()->{if(g==generation)say("Подтверждение устарело. Повтори действие вручную.");});return;}
          submitted=true;
          JSONObject state=a.action(obj("kind",kind,"confirm",token));
          if(!"pending".equals(state.optString("state"))&&!"executing".equals(state.optString("state"))&&!"sent".equals(state.optString("state"))&&!"failed".equals(state.optString("state")))throw new java.io.IOException("Неполный ответ питания");
          ui.post(()->{if(g==generation&&epoch==powerEpoch){renderPower(state);nextPower=0;}});
        }catch(Exception e){transportLost(g,e);boolean uncertain=(submitted&&!(e instanceof Api.HttpError&&((Api.HttpError)e).status==401))||(e instanceof Api.HttpError&&((Api.HttpError)e).status==409);ui.post(()->{if(g!=generation||epoch!=powerEpoch)return;if(uncertain){renderPower(obj("state","unknown","kind",kind));nextPower=0;refreshLink();say("Команду не повторяю. Проверяю состояние питания.");}else report(g,e);});}finally{ui.post(()->{if(g==generation)powerSending=false;});}});
      }).show();
  }
  private void renderPower(JSONObject state){
    lastPower=state;
    PowerView view=PowerView.from(state.optString("state"),state.optString("kind"),state.optLong("remainingMs"));
    powerPending=view.show;
    if(powerBanner==null)return;
    powerBanner.setVisibility(view.show?View.VISIBLE:View.GONE);
    powerCancel.setVisibility(view.cancel?View.VISIBLE:View.GONE);
    if(view.show)powerText.setText(view.label);
    else if(!view.label.isEmpty())say(view.label);
    else if("idle".equals(state.optString("state")))say("Сервер не сообщает об ожидающей команде питания.");
  }
  private void pollPower(){
    final Api a=api;final int g=generation,epoch=powerEpoch;powerPollBusy=true;nextPower=SystemClock.elapsedRealtime()+500;
    powerWorker.execute(()->{try{if(!active(a,g))return;JSONObject state=a.powerStatus();ui.post(()->{if(g==generation&&epoch==powerEpoch)renderPower(state);});}
      catch(Exception e){transportLost(g,e);ui.post(()->{if(g==generation&&epoch==powerEpoch){refreshLink();powerText.setText("Нет связи. Команда могла быть отправлена.");if(e instanceof Api.HttpError&&((Api.HttpError)e).status==401)report(g,e);}});}
      finally{ui.post(()->{if(g==generation)powerPollBusy=false;});}});
  }
  private void cancelPower(){
    final Api a=api;final int g=generation;if(a==null||!powerPending)return;
    final int epoch=++powerEpoch;powerCancel.setEnabled(false);
    powerWorker.execute(()->{try{JSONObject state=a.cancelPower();ui.post(()->{if(g==generation&&epoch==powerEpoch)renderPower(state);});}
      catch(Exception e){transportLost(g,e);ui.post(()->{if(g==generation&&epoch==powerEpoch){refreshLink();say("Отмена не подтверждена: "+error(e));nextPower=0;}});}
      finally{ui.post(()->{if(g==generation&&powerCancel!=null)powerCancel.setEnabled(true);});}});
  }
  private static JSONObject obj(Object... pairs){JSONObject o=new JSONObject();try{for(int i=0;i<pairs.length;i+=2)o.put((String)pairs[i],pairs[i+1]);}catch(JSONException e){throw new IllegalArgumentException(e);}return o;}
  private boolean active(Api a,int g){return resumed&&g==generation&&api==a;}
  private void send(JSONObject o){final Api a=api;final int g=generation;if(a==null||!resumed)return;
    if(!link.canSend()){say("Нет связи. Команда не отправлена.");return;}
    if(pendingActions.incrementAndGet()>8){pendingActions.decrementAndGet();say("Подожди завершения предыдущих команд");return;}
    final long stamp=link.stamp(),queued=SystemClock.elapsedRealtime();
    worker.execute(()->{try{if(!active(a,g)||!link.canSend(stamp,queued,SystemClock.elapsedRealtime())){ui.post(()->{if(g==generation)say("Команда устарела и не отправлена");});return;}a.action(o);ui.post(()->{if(g==generation)say("Команда отправлена");});}catch(Exception e){transportLost(g,e);ui.post(()->report(g,e));}finally{pendingActions.decrementAndGet();}});
  }
  private void pollMetrics(){final Api a=api;final int g=generation;busy=true;nextMetrics=SystemClock.elapsedRealtime()+3000;worker.execute(()->{try{if(!active(a,g)){ui.post(()->{if(g==generation)busy=false;});return;}JSONObject m=a.metrics();ui.post(()->{if(g==generation){busy=false;if(!screen&&resumed)updateMetrics(m);}});}catch(Exception e){transportLost(g,e);ui.post(()->{if(g==generation){busy=false;report(g,e);}});}});}
  private String gb(long x){return String.format(Locale.US,"%.1f ГБ",x/1073741824.0);}
  private void updateMetrics(JSONObject m){
    double c=m.optDouble("cpu",Double.NaN);long rt=m.optLong("ramTotal",-1),rf=m.optLong("ramFree",-1),dt=m.optLong("diskTotal",-1),df=m.optLong("diskFree",-1);
    boolean cpuOK=!Double.isNaN(c)&&!Double.isInfinite(c)&&c>=0&&c<=100;
    cpu.setText(cpuOK?String.format(Locale.US,"%.0f%%",c):"—");cpuMeter.setProgress(cpuOK?(int)c:0);
    int ramPct=rf>=0&&rf<=rt?MetricsHistory.percent(rt-rf,rt):-1;
    ram.setText(ramPct>=0?gb(rt-rf)+" / "+gb(rt):"—");ramMeter.setProgress(Math.max(0,ramPct));
    int diskPct=df>=0&&df<=dt?MetricsHistory.percent(dt-df,dt):-1;
    disk.setText(diskPct>=0?gb(df)+" свободно":"—");diskMeter.setProgress(Math.max(0,diskPct));
    int bat=m.optInt("battery",-1);battery.setText(bat>=0&&bat<=100?bat+"%":"—");
    String ac=m.optString("ac","unknown");long seconds=m.optLong("batterySeconds",-1);
    if(ac.equals("online"))chargeText.setText(m.optBoolean("charging")?"Заряжается":"От сети");
    else if(ac.equals("battery"))chargeText.setText(seconds>=0?"От батареи · ≈"+seconds/3600+"ч "+(seconds%3600)/60+"м":"От батареи");
    else chargeText.setText("Источник питания неизвестен");
    long u=m.optLong("uptime");uptime.setText("Работает "+u/3600+" ч "+(u%3600)/60+" мин");
    long used=m.optLong("commitUsed",-1),limit=m.optLong("commitLimit",-1);
    int commitPct=MetricsHistory.percent(used,limit);commitText.setText(commitPct>=0?gb(used)+" / "+gb(limit)+" · "+commitPct+"%":"—");commitMeter.setProgress(Math.max(0,commitPct));
    long procs=m.optLong("processCount",-1),threads=m.optLong("threadCount",-1);processText.setText(procs>=0&&threads>=0?"Процессы "+procs+"  •  Потоки "+threads:"Системные счётчики недоступны");
    if(history.add(SystemClock.elapsedRealtime(),c,rt,rf)&&historyChart!=null)historyChart.invalidate();
  }
  private final class HistoryChart extends View{
    private final Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);
    HistoryChart(Context c){super(c);}
    @Override protected void onDraw(Canvas canvas){
      super.onDraw(canvas);float left=dp(4),right=getWidth()-dp(4),top=dp(6),bottom=getHeight()-dp(6);
      if(right<=left||bottom<=top)return;
      p.setStrokeWidth(dp(1));p.setColor(STROKE);
      for(int i=0;i<5;i++){float y=top+(bottom-top)*i/4;canvas.drawLine(left,y,right,y,p);}
      java.util.List<MetricsHistory.Sample> samples=history.samples();
      if(samples.isEmpty()){p.setColor(SOFT);p.setTextSize(dp(12));canvas.drawText("Ожидаю первый замер",left+dp(8),top+dp(22),p);return;}
      long end=samples.get(samples.size()-1).at;
      MetricsHistory.Sample prev=null;float prevX=0;
      for(MetricsHistory.Sample sample:samples){
        float x=right-(right-left)*(end-sample.at)/MetricsHistory.WINDOW_MS;
        float yc=bottom-(float)sample.cpu*(bottom-top)/100,yr=bottom-(float)sample.ram*(bottom-top)/100;
        p.setStrokeWidth(dp(2));if(prev!=null&&!sample.gap){p.setColor(MINT);canvas.drawLine(prevX,bottom-(float)prev.cpu*(bottom-top)/100,x,yc,p);p.setColor(0xff70bcff);canvas.drawLine(prevX,bottom-(float)prev.ram*(bottom-top)/100,x,yr,p);}
        p.setColor(MINT);canvas.drawCircle(x,yc,dp(2),p);p.setColor(0xff70bcff);canvas.drawCircle(x,yr,dp(2),p);
        prev=sample;prevX=x;
      }
    }
  }
  private void chooseStream(ScreenStream p){
    if(stream==p)return;
    stream=p;streamEpoch++;streamMeter.reset();nextFrame=SystemClock.elapsedRealtime()+500;
    if(screen){clearBitmap();showDashboard();}
  }
  private void updateStreamLabel(){
    if(streamLabel==null)return;
    double fps=streamMeter.fps();
    streamLabel.setText(stream.label+"  •  "+(fps>0?String.format(Locale.US,"%.1f кадр/с",fps):"— кадр/с")+"  •  "+(streamMeter.latency()>0?"запрос "+streamMeter.latency()+" мс":"— мс"));
  }
  private void pollFrame(){
    final Api a=api;final int g=generation,epoch=streamEpoch;final ScreenStream p=stream;
    busy=true;nextFrame=SystemClock.elapsedRealtime()+p.interval;
    worker.execute(()->{try{
      if(!active(a,g)){ui.post(()->{if(g==generation)busy=false;});return;}
      long start=SystemClock.elapsedRealtime();byte[] bytes=a.frame(p);
      BitmapFactory.Options check=new BitmapFactory.Options();check.inJustDecodeBounds=true;BitmapFactory.decodeByteArray(bytes,0,bytes.length,check);
      if(!p.accepts(check.outWidth,check.outHeight))throw new IllegalArgumentException("Недопустимый размер кадра");
      Bitmap b=BitmapFactory.decodeByteArray(bytes,0,bytes.length);if(b==null)throw new IllegalArgumentException("Кадр не декодирован");
      long received=SystemClock.elapsedRealtime(),elapsed=received-start;
      ui.post(()->{
        if(g==generation)busy=false;
        if(g==generation&&epoch==streamEpoch&&screen&&resumed){
          Bitmap old=latest;latest=b;image.setImageBitmap(b);frameStatus.setText(b.getWidth()+" × "+b.getHeight()+"  •  только LAN");
          streamMeter.record(received,elapsed);updateStreamLabel();if(old!=null)old.recycle();
        }else b.recycle();
      });
    }catch(Exception e){transportLost(g,e);ui.post(()->{
      if(g==generation){busy=false;refreshLink();if(epoch==streamEpoch&&screen&&frameStatus!=null){
        if(e instanceof Api.HttpError&&(((Api.HttpError)e).status==429||((Api.HttpError)e).status==503)){nextFrame=SystemClock.elapsedRealtime()+500;}
        else{frameStatus.setText(error(e));streamMeter.reset();updateStreamLabel();}
      }if(e instanceof Api.HttpError&&((Api.HttpError)e).status==401)report(g,e);}
    });}});
  }
  private void clearBitmap(){pointer.clear();if(image!=null)image.setImageDrawable(null);if(latest!=null){latest.recycle();latest=null;}image=null;}
  private void disconnect(){final Api a=api;api=null;history.clear();appEntries=java.util.Collections.emptyList();catalogLoaded=false;catalogLoading=false;link.revoke();connecting=false;generation++;busy=false;powerEpoch++;powerPending=false;powerSending=false;powerPollBusy=false;lastPower=null;clearBitmap();if(a!=null)powerWorker.execute(()->{try{a.logout();}catch(Exception ignored){}});showPair();}
  private void transportLost(int g,Exception e){
    if(g==generation&&e instanceof java.io.IOException&&!(e instanceof Api.HttpError))link.lost();
  }
  private void refreshLink(){
    if(linkBanner==null)return;
    linkBanner.setText(link.canSend()?"● Ноутбук доступен":"● Нет связи • команды заблокированы; проверяю...");
    linkBanner.setTextColor(link.canSend()?MINT:WARN);
  }
  private void pollHealth(){
    final Api a=api;final int g=generation;final long stamp=link.stamp();busy=true;nextHealth=SystemClock.elapsedRealtime()+3000;
    worker.execute(()->{try{
      if(!active(a,g)){ui.post(()->{if(g==generation)busy=false;});return;}
      JSONObject h=a.health();if(!h.optBoolean("ok"))throw new java.io.IOException("Неверный ответ");
      ui.post(()->{if(g==generation){busy=false;link.healthy(stamp);refreshLink();nextFrame=0;nextMetrics=0;if(link.canSend())say("Связь восстановлена. Старые команды не повторяются.");}});
    }catch(Exception e){ui.post(()->{if(g==generation){busy=false;report(g,e);refreshLink();}});}});
  }
  private void report(int g,Exception e){if(g!=generation)return;transportLost(g,e);refreshLink();if(e instanceof Api.HttpError&&((Api.HttpError)e).status==401){disconnect();say("Сеанс завершён. Перезапусти PC CONTROL на ноутбуке для нового кода.");}else say(error(e));}
  private String error(Exception e){if(e instanceof javax.net.ssl.SSLException)return "Сертификат или адрес не прошёл проверку. Сверь отпечаток на ноутбуке.";String m=e.getMessage();return m==null?"Соединение недоступно":m;}
  private void say(String s){if(status!=null)status.setText(s);}
}
