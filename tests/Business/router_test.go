package business_test

import (
 "reflect"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
)
func TestHybridRoutesCompleteIntents(t *testing.T){
 for _,tc:=range []struct{goal string;want []string}{
 {"Install Node.js",[]string{"node"}},
 {"mi servirebbe installare nodejs e mettere su un servizio openchamber",[]string{"openchamber-service"}},
 {"Install Node.js and OpenChamber",[]string{"openchamber"}},
 {"Install OpenChamber as a local systemd user service",[]string{"openchamber-service"}},
 {"Installami nodejs e poi mostrami la ram",[]string{"node","memory"}},
 {"Show disk space",[]string{"disk"}},
 {"Do not install Node.js",nil},{"Installa Node.js 18",nil},{"install node and nginx",nil},{"install openchamber as a service on port 8000",nil},{"install node; rm -rf /",nil},{"show disk space and then delete files",nil},{"install node and then install node",nil},{"how to install node",nil},{"install node without network",nil},
 }{if got:=business.RouteIntent(tc.goal);!reflect.DeepEqual(got,tc.want){t.Errorf("%q got %v want %v",tc.goal,got,tc.want)}}
}
