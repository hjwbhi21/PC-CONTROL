package com.pccontrol.mobile;

import com.google.zxing.*;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;
import java.util.*;

final class QrDecoder {
  private QrDecoder(){}
  // Reads only the luminance plane of an explicitly requested camera preview.
  static String decode(byte[] y,int width,int height){
    if(y==null||width<32||height<32||width>1920||height>1920||(long)width*height>y.length)return null;
    try{
      PlanarYUVLuminanceSource src=new PlanarYUVLuminanceSource(y,width,height,0,0,width,height,false);
      Map<DecodeHintType,Object> hints=new EnumMap<>(DecodeHintType.class);hints.put(DecodeHintType.TRY_HARDER,true);
      Result r=new QRCodeReader().decode(new BinaryBitmap(new HybridBinarizer(src)),hints);
      return r.getText();
    }catch(ReaderException|IllegalArgumentException e){return null;}
  }
}
