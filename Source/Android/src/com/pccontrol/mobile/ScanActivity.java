package com.pccontrol.mobile;

import android.Manifest;
import android.app.Activity;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.ImageFormat;
import android.hardware.Camera;
import android.os.*;
import android.view.*;
import android.widget.*;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicBoolean;

@SuppressWarnings("deprecation")
public final class ScanActivity extends Activity implements SurfaceHolder.Callback, Camera.PreviewCallback {
  public static final String PAYLOAD="com.pccontrol.mobile.PAIRING_PAYLOAD";
  private final Handler ui=new Handler(Looper.getMainLooper());
  private final ExecutorService decoder=Executors.newSingleThreadExecutor();
  private final AtomicBoolean decoding=new AtomicBoolean();
  private SurfaceView surface;
  private TextView message;
  private Camera camera;
  private boolean resumed,ready,permissionRequested,complete;
  private volatile int generation;
  private int width,height;
  private long lastDecode;
  @Override public void onCreate(Bundle b){
    super.onCreate(b);
    getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
    LinearLayout l=new LinearLayout(this);l.setOrientation(LinearLayout.VERTICAL);l.setBackgroundColor(0xff08121b);
    l.setOnApplyWindowInsetsListener((v,i)->{v.setPadding(i.getSystemWindowInsetLeft(),i.getSystemWindowInsetTop(),i.getSystemWindowInsetRight(),i.getSystemWindowInsetBottom());return i;});
    TextView title=new TextView(this);title.setText("PC CONTROL  •  Сканирование QR");title.setTextSize(20);title.setTextColor(0xff76f6d2);title.setPadding(24,22,24,16);l.addView(title);
    message=new TextView(this);message.setText("Наведи камеру на QR-код в консоли ноутбука. Держи весь квадрат в кадре.");message.setTextColor(0xffe8f4f6);message.setPadding(24,10,24,18);l.addView(message);
    surface=new SurfaceView(this);surface.getHolder().addCallback(this);l.addView(surface,new LinearLayout.LayoutParams(-1,0,1));
    Button cancel=new Button(this);cancel.setText("Отмена — ввести вручную");cancel.setOnClickListener(v->finish());l.addView(cancel,new LinearLayout.LayoutParams(-1,-2));setContentView(l);l.requestApplyInsets();
  }
  @Override protected void onResume(){super.onResume();resumed=true;
    if(checkSelfPermission(Manifest.permission.CAMERA)!=PackageManager.PERMISSION_GRANTED){
      if(!permissionRequested){permissionRequested=true;requestPermissions(new String[]{Manifest.permission.CAMERA},7);}
    }else openIfReady();
  }
  @Override public void onRequestPermissionsResult(int request,String[] permissions,int[] grants){
    super.onRequestPermissionsResult(request,permissions,grants);
    if(request==7){if(grants.length>0&&grants[0]==PackageManager.PERMISSION_GRANTED)openIfReady();else message.setText("Камера не разрешена. Нажми «Отмена» и введи код вручную.");}
  }
  @Override protected void onPause(){resumed=false;release();super.onPause();}
  @Override protected void onDestroy(){release();ui.removeCallbacksAndMessages(null);decoder.shutdownNow();super.onDestroy();}
  @Override public void surfaceCreated(SurfaceHolder h){ready=true;openIfReady();}
  @Override public void surfaceChanged(SurfaceHolder h,int format,int w,int hgt){ready=true;openIfReady();}
  @Override public void surfaceDestroyed(SurfaceHolder h){ready=false;release();}
  private void openIfReady(){
    if(!resumed||!ready||camera!=null||complete||checkSelfPermission(Manifest.permission.CAMERA)!=PackageManager.PERMISSION_GRANTED)return;
    try{
      int chosen=-1;Camera.CameraInfo info=new Camera.CameraInfo();for(int i=0;i<Camera.getNumberOfCameras();i++){Camera.getCameraInfo(i,info);if(info.facing==Camera.CameraInfo.CAMERA_FACING_BACK){chosen=i;break;}}
      if(chosen<0)throw new IllegalStateException("Нет задней камеры");
      camera=Camera.open(chosen);Camera.getCameraInfo(chosen,info);
      Camera.Parameters p=camera.getParameters();
      List<Integer> formats=p.getSupportedPreviewFormats();if(formats==null||!formats.contains(ImageFormat.NV21))throw new IllegalStateException("Камера не поддерживает NV21");
      p.setPreviewFormat(ImageFormat.NV21);
      Camera.Size best=null;long bestDistance=Long.MAX_VALUE;
      List<Camera.Size> sizes=p.getSupportedPreviewSizes();
      if(sizes!=null)for(Camera.Size s:sizes){if(s.width<320||s.height<240||s.width>1920||s.height>1080)continue;long distance=Math.abs((long)s.width*s.height-1280L*720);if(distance<bestDistance){bestDistance=distance;best=s;}}
      if(best!=null)p.setPreviewSize(best.width,best.height);
      List<String> focus=p.getSupportedFocusModes();if(focus!=null&&focus.contains(Camera.Parameters.FOCUS_MODE_CONTINUOUS_PICTURE))p.setFocusMode(Camera.Parameters.FOCUS_MODE_CONTINUOUS_PICTURE);
      if(p.getSupportedFlashModes()!=null&&p.getSupportedFlashModes().contains(Camera.Parameters.FLASH_MODE_OFF))p.setFlashMode(Camera.Parameters.FLASH_MODE_OFF);
      camera.setParameters(p);Camera.Size actual=camera.getParameters().getPreviewSize();width=actual.width;height=actual.height;if(width>1920||height>1920||width<32||height<32)throw new IllegalStateException("Неподдерживаемый размер");
      int rotation=getWindowManager().getDefaultDisplay().getRotation();int degrees=rotation==Surface.ROTATION_90?90:rotation==Surface.ROTATION_180?180:rotation==Surface.ROTATION_270?270:0;
      camera.setDisplayOrientation((info.orientation-degrees+360)%360);
      camera.setPreviewDisplay(surface.getHolder());camera.setPreviewCallback(this);camera.startPreview();
      message.setText("Наведи камеру на QR-код PC CONTROL. Скан только локальный, фото не сохраняется.");
    }catch(Exception e){release();message.setText("Камера недоступна. Закрой сканер и введи значения вручную.");}
  }
  private void release(){
    generation++;
    Camera c=camera;camera=null;
    if(c!=null){try{c.setPreviewCallback(null);}catch(Exception ignored){}try{c.stopPreview();}catch(Exception ignored){}try{c.release();}catch(Exception ignored){}}
  }
  @Override public void onPreviewFrame(byte[] data,Camera c){
    long now=SystemClock.elapsedRealtime();
    if(!resumed||complete||camera!=c||data==null||now-lastDecode<300||decoder.isShutdown()||!decoding.compareAndSet(false,true))return;
    if((long)width*height>data.length){decoding.set(false);return;}
    lastDecode=now;final int g=generation,w=width,h=height;byte[] y=Arrays.copyOf(data,w*h);
    decoder.execute(()->{
      String result=QrDecoder.decode(y,w,h);
      boolean valid=false;if(result!=null)try{Pairing.parsePayload(result);valid=true;}catch(IllegalArgumentException ignored){}
      final boolean ok=valid;ui.post(()->{decoding.set(false);if(g!=generation||!resumed||complete)return;
        if(ok){complete=true;release();Intent out=new Intent();out.putExtra(PAYLOAD,result);setResult(RESULT_OK,out);finish();}
        else if(result!=null)message.setText("Это не QR-код PC CONTROL. Наведи на код в окне ноутбука.");
      });
    });
  }
}
