package com.pccontrol.mobile;

final class LinkState {
 private boolean verified=false,revoked=false;
 private long epoch=0;
 synchronized boolean canSend(){return verified&&!revoked;}
 synchronized long stamp(){return epoch;}
 synchronized boolean canSend(long stamp,long queued,long now){return canSend()&&epoch==stamp&&now>=queued&&now-queued<=1500;}
 synchronized void healthy(){if(!revoked)verified=true;}
 synchronized void healthy(long stamp){if(epoch==stamp)healthy();}
 synchronized void lost(){verified=false;epoch++;}
 synchronized void revoke(){verified=false;revoked=true;epoch++;}
}
