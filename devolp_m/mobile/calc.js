var RATES={"черновая":145000,"чистовая":210000};
function calculate(lot,area,finish){
if(!/^[0-9]+$/.test(lot))return null;
var a=parseFloat(String(area).replace(",","."));
if(!(a>0)||!isFinite(a))return null;
var r=RATES[finish];
if(r===undefined)return null;
return Math.round(a*r);
}
