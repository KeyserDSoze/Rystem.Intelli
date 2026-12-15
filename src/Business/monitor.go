package business

import (
 "context"
 "fmt"
 "time"
)
// Monitor runs in the foreground, bounded by count and context. Only one
// user-reviewed repair can occur per invocation; unresolved failures stop.
func Monitor(ctx context.Context,interval time.Duration,count int,check,repair func(context.Context)error,report func(string))error{
 if interval<5*time.Second||interval>time.Hour||count<1||count>100||check==nil||report==nil{return fmt.Errorf("monitor requires interval 5s–1h, count 1–100 and a health check")}
 repaired:=false
 for i:=1;i<=count;i++{
  if e:=ctx.Err();e!=nil{return e}
  if e:=check(ctx);e!=nil{
   report(fmt.Sprintf("Check %d/%d unhealthy: %v",i,count,e))
   if ctx.Err()!=nil{return ctx.Err()}
   if repair==nil||repaired{return fmt.Errorf("service unhealthy; monitor stopped")}
   repaired=true;report("One reviewed restart may be attempted")
   if e=repair(ctx);e!=nil{return e}
   if e=check(ctx);e!=nil{return fmt.Errorf("service still unhealthy after restart: %w",e)}
  }
  report(fmt.Sprintf("Check %d/%d healthy",i,count))
  if i<count{timer:=time.NewTimer(interval);select{case <-ctx.Done():timer.Stop();return ctx.Err();case <-timer.C:}}
 };return nil
}
