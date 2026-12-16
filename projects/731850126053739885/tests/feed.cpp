#include "../src/Engine.hpp"
#include <cassert>
int main(){
 using dc::Effect;
 assert(dc::feedText(Effect::Name,"",1)=="+ Followed - Name in level");
 assert(dc::feedText(Effect::Jump,"rose",1)=="1x Rose - Force jump");
 assert(dc::feedText(Effect::Mini,"likes",100)=="+ 100 likes");
 assert(dc::feedText(Effect::Mini,"milestone",1000)=="1,000 likes - Mini icon");
 assert(dc::feedText(Effect::Mini,"likes",1500)=="+ 1,500 likes");
 assert(dc::feedText(Effect::Avatar,"",1)=="Avatar takeover");
 assert(dc::feedText(Effect::Giant,"",1)=="Giant icon");
}
