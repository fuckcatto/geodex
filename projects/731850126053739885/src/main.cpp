#include <Geode/Geode.hpp>
#include <Geode/modify/PlayLayer.hpp>
#include <Geode/modify/GJBaseGameLayer.hpp>
#include <Geode/modify/MenuLayer.hpp>
#include <Geode/modify/PauseLayer.hpp>
#include <Geode/ui/Popup.hpp>
#include <Geode/ui/GeodeUI.hpp>
#include <Geode/binding/CCMenuItemSpriteExtra.hpp>
#include "Engine.hpp"
#include <Geode/binding/FMODAudioEngine.hpp>
#include <chrono>
#include <ctime>
#include <cstdio>
#include <deque>
#include <type_traits>
#ifdef GEODE_IS_WINDOWS
#define WIN32_LEAN_AND_MEAN
#include <Windows.h>
#endif
using namespace geode::prelude;
namespace {
using Clock=std::chrono::steady_clock;
PlayLayer* active=nullptr;
dc::Engine engine;
std::mt19937 rng{std::random_device{}()};
float speedFactor=1.f;
using E=dc::Effect;using G=dc::Group;
struct Tag{CCLabelBMFont* node;float age=0;bool seen=false;};
CCSprite* picture(char const* filename,float w,float h){
 auto path=std::string("formline.dash-chaos/")+filename;
 auto spr=CCSprite::create(path.c_str());if(!spr)return nullptr;
 auto sz=spr->getContentSize();if(sz.width>0&&sz.height>0){spr->setScaleX(w/sz.width);spr->setScaleY(h/sz.height);}return spr;
}
const char* avatarFor(std::string const& user){static const char* names[]={"avatar0.png","avatar1.png","avatar2.png","avatar3.png","avatar4.png","avatar5.png"};unsigned hash=0;for(unsigned char c:user)hash=hash*31+c;return names[hash%6];}
CCLabelTTF* textAt(CCNode* parent,std::string const& text,float size,float x,float y,bool left=true,float maxWidth=0){
 auto l=CCLabelTTF::create(text.c_str(),"Arial",size);if(!l)return nullptr;
 l->setAnchorPoint({left?0.f:.5f,.5f});l->setPosition({x,y});if(maxWidth>0&&l->getContentSize().width>maxWidth)l->setScale(maxWidth/l->getContentSize().width);parent->addChild(l);return l;
}
std::string timeNow(){std::time_t now=std::time(nullptr);auto t=std::localtime(&now);char buf[16]="--:--:--";if(t)std::strftime(buf,sizeof(buf),"%H:%M:%S",t);return buf;}
struct FeedRow{CCNode* node;float y;};

struct PlayerState{
 dc::Baseline<bool> mini,flip,reverse,visible; int sizeTarget=0;
 dc::Baseline<float> gravity,sx,sy;
};
}
class $modify(DashChaosUpdate,GJBaseGameLayer){
 void update(float dt){if(active && static_cast<GJBaseGameLayer*>(active)==this)dt*=speedFactor;GJBaseGameLayer::update(dt);}
};
class $modify(DashChaosPlay,PlayLayer){
 struct Fields{
  CCLabelTTF* hud=nullptr; CCNode* feed=nullptr; CCNode* feedContent=nullptr; CCSprite* feedBG=nullptr; CCLabelTTF* feedStatus=nullptr; CCSprite* avatar=nullptr;
  std::deque<FeedRow> rows; PlayerState p1,p2; std::vector<Tag> tags;
  dc::RespawnGuard guard; bool deadCleared=false,normalUnranked=false,releaseOnReset=false;
  std::array<bool,17> keys{}; bool armed=false,jumpHeld=false,simulate=false;
  float simLeft=0.f; unsigned simIndex=0;
  float jumpLeft=0, noticeLeft=0; std::string notice="",lastHud="",lastFeedStatus="";
  Clock::time_point last=Clock::now(); int64_t likes=0;
  dc::EventQueue queue; std::uint64_t nextId=1;
 };
 bool init(GJGameLevel* level,bool noObjects){
  if(!PlayLayer::init(level,noObjects))return false;
  active=this;engine.clear();speedFactor=1;
  auto s=CCDirector::sharedDirector()->getWinSize();
  auto hud=textAt(this," ",9.f,s.width/2,s.height-26,false,s.width-20);m_fields->hud=hud;
  if(hud){reorderChild(hud,999);hud->setString("");}
  makeFeed();
  return true;
 }
 bool sandboxAvailable(){return Mod::get()->getSettingValue<bool>("enabled")&&(m_isPracticeMode||(Mod::get()->getSettingValue<bool>("normal-sandbox")&&m_level&&m_level->m_levelType==GJLevelType::Editor));}
 void protectRun(){if(m_fields->armed&&!m_isPracticeMode&&m_level&&m_level->m_levelType==GJLevelType::Editor)m_fields->normalUnranked=true;if(m_fields->normalUnranked)m_isTestMode=true;}
 void makeFeed(){auto& f=*m_fields.operator->();auto sz=CCDirector::sharedDirector()->getWinSize();
  const float scale=std::min(.85f,(sz.width*.38f)/240.f);
  f.feed=CCNode::create();f.feed->setPosition({8.f,sz.height-34.f-180.f*scale});f.feed->setScale(scale);addChild(f.feed,1000);f.feed->setVisible(false);
  f.feedBG=picture("feed.png",240,180);if(f.feedBG){f.feedBG->setPosition({120,90});f.feed->addChild(f.feedBG);}
  auto header=textAt(f.feed,"Events",13,12,164,true,140);if(header)header->setColor({245,246,249});
  auto offline=textAt(f.feed,"Offline",9,198,164,true,33);if(offline)offline->setColor({174,181,193});
  auto stencil=CCLayerColor::create({255,255,255,255},224,130);stencil->setPosition({8,18});
  auto clip=CCClippingNode::create(stencil);clip->setAlphaThreshold(.5f);f.feed->addChild(clip);
  f.feedContent=CCNode::create();clip->addChild(f.feedContent);
  f.feedStatus=textAt(f.feed,"",9,12,8,true,216);
 }
 void feedEvent(std::string user,E e,std::string kind="",int count=1){auto& f=*m_fields.operator->();if(!f.feedContent)return;
  user=dc::safeName(user);auto row=CCNode::create();f.feedContent->addChild(row);row->setPosition({0,-12});
  auto profile=picture(avatarFor(user),26,26);if(profile){profile->setPosition({27,16});row->addChild(profile);}
  bool follow=e==E::Name;bool likes=kind=="likes"||kind=="milestone";const char* glyph=follow?"follow.png":likes?"heart.png":kind=="rose"?"rose.png":e==E::Avatar?"avatar.png":"spark.png";
  auto icon=picture(glyph,12,12);if(icon){icon->setPosition({49,9});row->addChild(icon);}
  auto name=textAt(row,user,11,43,23,true,128);if(name)name->setColor({245,245,249});
  auto details=textAt(row,dc::feedText(e,kind,count),10,59,9,true,168);if(details)details->setColor({220,225,232});
  auto time=textAt(row,timeNow(),8,183,23,true,44);if(time)time->setColor({168,177,190});
  f.rows.push_front({row,-12.f});if(f.rows.size()>5){f.rows.back().node->removeFromParentAndCleanup(true);f.rows.pop_back();}
  if(Mod::get()->getSettingValue<bool>("event-sound")){auto audio=FMODAudioEngine::get();auto path=(Mod::get()->getResourcesDir()/"event.wav").string();if(audio)audio->playEffect(path.c_str(),1.f,0.f,.20f);}
 }
 void updateFeed(float dt){auto& f=*m_fields.operator->();if(!f.feed)return;f.feed->setVisible(f.armed);
  if(f.feedBG){auto opacity=std::clamp<int64_t>(Mod::get()->getSettingValue<int64_t>("feed-opacity"),50,75);f.feedBG->setOpacity(static_cast<GLubyte>(std::min<int64_t>(255,opacity*255/100)));}
  unsigned i=0;for(auto& r:f.rows){float target=19.f+32.f*i++;r.y+=(target-r.y)*std::min(1.f,dt*15.f);r.node->setPositionY(r.y);}
  if(f.feedStatus){std::string status=f.guard.sizeLocked?"Size effects paused":f.queue.size()?std::to_string(f.queue.size())+" pending":"";if(status!=f.lastFeedStatus){f.lastFeedStatus=status;f.feedStatus->setString(status.c_str());}}
 }
 void clearAvatar(){auto& f=*m_fields.operator->();if(f.avatar){f.avatar->removeFromParentAndCleanup(true);f.avatar=nullptr;}}
 void setAvatar(std::string const& user){clearAvatar();if(!m_player1||!m_objectLayer)return;auto spr=picture(avatarFor(user),24,24);if(!spr)return;m_objectLayer->addChild(spr,100);m_fields->avatar=spr;tickAvatar();}
 void tickAvatar(){auto& f=*m_fields.operator->();if(!f.avatar||!m_player1||!m_player1->getParent()||!m_objectLayer)return;auto pos=m_objectLayer->convertToNodeSpace(m_player1->getParent()->convertToWorldSpace(m_player1->getPosition()));f.avatar->setPosition(pos);f.avatar->setVisible(m_player1->isVisible()&&!m_player1->m_isDead);float sz=m_player1->m_vehicleSize<1.f?15.f:24.f;auto d=f.avatar->getContentSize();if(d.width>0&&d.height>0){f.avatar->setScaleX(sz/d.width);f.avatar->setScaleY(sz/d.height);}}
 void unlockSize(){m_fields->guard.unlock();say("Size effects re-enabled");}
 void stopSandbox(){auto& f=*m_fields.operator->();f.simulate=false;clearAttempt();f.queue.clear();f.armed=false;f.likes=0;f.simIndex=0;f.simLeft=0;f.notice.clear();f.noticeLeft=0;f.lastHud.clear();f.lastFeedStatus.clear();for(auto& row:f.rows)if(row.node)row.node->removeFromParentAndCleanup(true);f.rows.clear();if(f.hud)f.hud->setString("");if(f.feedStatus)f.feedStatus->setString("");if(f.feed)f.feed->setVisible(false);}
 bool armSandbox(){if(!sandboxAvailable())return false;if(!m_fields->armed){m_fields->guard.reset();m_fields->last=Clock::now();}if(!m_isPracticeMode){m_fields->normalUnranked=true;protectRun();}m_fields->armed=true;if(m_fields->feed)m_fields->feed->setVisible(true);return true;}
 bool sandboxArmed(){return m_fields->armed;}
 bool simulationRunning(){return m_fields->simulate;}
 std::size_t pendingCount(){return m_fields->queue.size();}
 int64_t simulatedLikes(){return m_fields->likes;}
 void addLikes(int64_t count){auto& f=*m_fields.operator->();if(!armSandbox())return;auto goal=std::max<int64_t>(100,Mod::get()->getSettingValue<int64_t>("likes-goal"));feedEvent("test_liker",E::Mini,"likes",static_cast<int>(count));f.likes+=count;while(f.likes>=goal){f.likes-=goal;enqueue(E::Mini,"collective_likes",3.f);}say("Test likes: "+std::to_string(f.likes)+"/"+std::to_string(goal));}
 void simulateStream(bool value){if(!value){m_fields->simulate=false;return;}if(armSandbox()){m_fields->simulate=true;m_fields->simLeft=0.f;}}
 void simulateBurst(){if(!armSandbox())return;enqueue(E::Mini,"test_alex");enqueue(E::Fast,"test_milo");enqueue(E::Flip,"test_sam");enqueue(E::Giant,"test_jules");enqueue(E::Name,"test_follower");}
 void say(std::string message){m_fields->notice=std::move(message);m_fields->noticeLeft=3.f;}
 void releaseJump(){if(m_fields->jumpHeld){m_fields->jumpHeld=false;handleButton(false,1,true);}m_fields->jumpLeft=0;}
 template<class T,class Setter> void applyOverride(dc::Baseline<T>& b,T actual,bool enabled,T value,Setter set){
  auto intended=b.observe(actual);
  if(enabled){if(actual!=value)set(value);b.record(value);}
  else if(b.applied){if(actual!=intended)set(intended);b.reset();}
 }
 void syncPlayer(PlayerObject* p,PlayerState& st,bool apply){
  if(!p||p->m_isDead)return;
  // Size override: mini is native; giant is a visual approximation only.
  bool size=apply&&engine.active(G::Size);bool giant=size&&engine.at(G::Size).effect==E::Giant;
  int target=size?(giant?2:1):0;
  if(st.sizeTarget!=target){
   bool wasMini=p->m_vehicleSize<1.f;
   if(!st.sizeTarget)st.mini.observe(wasMini);
   if(st.sizeTarget==2){if(st.sx.applied)p->setScaleX(st.sx.intended);if(st.sy.applied)p->setScaleY(st.sy.intended);st.sx.reset();st.sy.reset();}
   bool desired=target==0?st.mini.intended:target==1;
   st.sizeTarget=target; // Set before calling native code; don't retry on every frame.
   if(wasMini!=desired)p->togglePlayerScale(desired,true);
   if(p->m_isDead||m_fields->deadCleared)return;
   if(target){st.mini.record(p->m_vehicleSize<1.f);}
   else st.mini.reset();
   if(target==2){float x=p->getScaleX(),y=p->getScaleY();st.sx.observe(x);st.sy.observe(y);st.sx.record(x*1.6f);st.sy.record(y*1.6f);p->setScaleX(x*1.6f);p->setScaleY(y*1.6f);}
  }
  bool intendedFlip=st.flip.observe(p->m_isUpsideDown);
  applyOverride(st.flip,p->m_isUpsideDown,apply&&engine.active(G::GravityDirection),!intendedFlip,[&](bool v){p->flipGravity(v,true);});
  float g=static_cast<float>(p->m_gravityMod);float base=st.gravity.observe(g);
  applyOverride(st.gravity,g,apply&&engine.active(G::GravityStrength),base*.5f,[&](float v){p->m_gravityMod=v;});
  bool direction=st.reverse.observe(p->m_isGoingLeft);
  applyOverride(st.reverse,p->m_isGoingLeft,apply&&engine.active(G::Direction)&&!m_isPlatformer,!direction,[&](bool v){p->doReversePlayer(v);});
  applyOverride(st.visible,p->isVisible(),apply&&engine.active(G::Visibility),false,[&](bool v){p->setVisible(v);});
 }
 void sync(bool apply){
  // Detect observable native changes before applying overrides. Exact same-value
  // portal writes still need dedicated engine hooks in a runtime-tested build.
  if(apply){
   auto check=[&](PlayerObject* p,PlayerState& st){if(!p)return;
    if(st.mini.nativeChange((p->m_vehicleSize < 1.0f))){engine.portal(G::Size);st.mini.reset();st.sx.reset();st.sy.reset();st.sizeTarget=0;}
    if(st.flip.nativeChange(p->m_isUpsideDown)){engine.portal(G::GravityDirection);st.flip.reset();}
    if(st.gravity.nativeChange(static_cast<float>(p->m_gravityMod))){engine.portal(G::GravityStrength);st.gravity.reset();}
    if(st.reverse.nativeChange(p->m_isGoingLeft)){engine.portal(G::Direction);st.reverse.reset();}
   };
   check(m_player1,m_fields->p1);if(m_gameState.m_isDualMode)check(m_player2,m_fields->p2);
   if(m_isPlatformer||m_gameState.m_isDualMode)engine.portal(G::Direction);
  }
  syncPlayer(m_player1,m_fields->p1,apply);if(m_fields->deadCleared)return;
  // Do not modify an inactive P2 or accidentally make it visible.
  if(m_gameState.m_isDualMode)syncPlayer(m_player2,m_fields->p2,apply);
  else if(m_player2)syncPlayer(m_player2,m_fields->p2,false);
  speedFactor=apply&&engine.active(G::Speed)?(engine.at(G::Speed).effect==E::Fast?1.25f:.8f):1.f;
 }
 void removeTags(){for(auto& t:m_fields->tags)if(t.node)t.node->removeFromParentAndCleanup(true);m_fields->tags.clear();}
 void clearAttempt(bool restore=true){auto& f=*m_fields.operator->();if(restore&&m_player1&&!m_player1->m_isDead){releaseJump();sync(false);}else{f.releaseOnReset|=f.jumpHeld;f.jumpHeld=false;f.jumpLeft=0;}engine.clear();removeTags();clearAvatar();speedFactor=1.f;f.p1={};f.p2={};}
 void resetLevel(){auto& f=*m_fields.operator->();clearAttempt(false);protectRun();PlayLayer::resetLevel();protectRun();if(f.releaseOnReset){f.releaseOnReset=false;handleButton(false,1,true);}f.deadCleared=false;f.guard.reset();f.simLeft=std::max(f.simLeft,3.f);f.last=Clock::now();}
 void onQuit(){protectRun();clearAttempt(false);if(active==this)active=nullptr;PlayLayer::onQuit();}
 void levelComplete(){protectRun();stopSandbox();protectRun();PlayLayer::levelComplete();}
 void destroyPlayer(PlayerObject* p,GameObject* o){auto& f=*m_fields.operator->();protectRun();
  if(f.armed&&!f.deadCleared&&p&&o&&engine.blockDeath()){say("Protected!");return;}
  if(!f.deadCleared){f.deadCleared=true;f.guard.death(engine.active(G::Size));clearAttempt(false);f.simLeft=std::max(f.simLeft,3.f);if(f.guard.sizeLocked){f.simulate=false;f.queue.discard([](auto const& e){return e.effect==E::Mini||e.effect==E::Giant||e.effect==E::Chaos;});say("Size paused after repeated deaths");}}
  PlayLayer::destroyPlayer(p,o);
 }
 void worldName(std::string user){
  if(!m_player1||!m_objectLayer)return;
  auto label=CCLabelBMFont::create(user.c_str(),"bigFont.fnt");if(!label)return;
  label->setScale(.45f);label->setOpacity(190);label->setAnchorPoint({m_player1->m_isGoingLeft?1.f:0.f,.5f});
  auto parent=m_player1->getParent(); if(!parent)return;
  auto screen=parent->convertToWorldSpace(m_player1->getPosition());auto win=CCDirector::sharedDirector()->getWinSize();
  // Anchor the first character just beyond the next visible edge, not on the player.
  auto pos=m_objectLayer->convertToNodeSpace({m_player1->m_isGoingLeft?-3.f:win.width+3.f,std::clamp(screen.y+24.f,35.f,win.height-45.f)});
  label->setPosition(pos);
  m_objectLayer->addChild(label,40);m_fields->tags.push_back({label});
  if(m_fields->tags.size()>16){m_fields->tags.front().node->removeFromParentAndCleanup(true);m_fields->tags.erase(m_fields->tags.begin());}
 }
 void tickTags(float dt){
  auto s=CCDirector::sharedDirector()->getWinSize();auto& tags=m_fields->tags;
  for(auto it=tags.begin();it!=tags.end();){it->age+=dt;auto n=it->node;auto parent=n->getParent();auto p=parent?parent->convertToWorldSpace(n->getPosition()):CCPoint{};
   auto width=n->getContentSize().width*n->getScale();float left=p.x-(n->getAnchorPoint().x*width),right=left+width;
   bool onscreen=parent&&right>=0&&left<=s.width&&p.y>=-30&&p.y<=s.height+30;it->seen|=onscreen;
   if(!parent||(it->seen&&!onscreen)||it->age>45.f){n->removeFromParentAndCleanup(true);it=tags.erase(it);}else ++it;
  }
 }
 void activate(E e,std::string user,float duration=0){
  if(!m_fields->armed||!sandboxAvailable()||!m_player1||m_player1->m_isDead)return;
  protectRun();if(m_fields->guard.sizeLocked&&(e==E::Mini||e==E::Giant||e==E::Chaos)){say("Size safety lock");return;}
  if(e==E::Reverse&&(m_isPlatformer||m_gameState.m_isDualMode)){say("Reverse unavailable in this mode");return;}
  if(e==E::Jump){if(!m_fields->jumpHeld){m_fields->jumpHeld=true;handleButton(true,1,true);}if(!m_fields->deadCleared)m_fields->jumpLeft=.09f;}
  else if(e==E::Name)worldName(user);
  else if(e==E::Avatar)setAvatar(user);
  else if(e==E::Chaos){engine.chaos(rng,user,!m_isPlatformer&&!m_gameState.m_isDualMode);}
  else {if(duration<=0 && dc::definition(e) && e!=E::Shield)duration=dc::definition(e)->duration*static_cast<float>(Mod::get()->getSettingValue<int64_t>("duration-percent"))/100.f;engine.apply(e,user,duration);}
  if(m_player1&&!m_player1->m_isDead&&!m_fields->deadCleared)sync(true);
 }
 void enqueue(E e,std::string user,float duration=0){
  auto& f=*m_fields.operator->();if(!f.armed||!sandboxAvailable())return;
  if(f.guard.sizeLocked&&(e==E::Mini||e==E::Giant||e==E::Chaos)){say("Size effects paused");return;}
  if(f.queue.push({f.nextId++,e,user,duration})==dc::Enqueue::Full)say("Local queue full");
  else feedEvent(user,e,user=="collective_likes"?"milestone":e==E::Jump?"rose":"",user=="collective_likes"?static_cast<int>(Mod::get()->getSettingValue<int64_t>("likes-goal")):1);
 }
 void postUpdate(float dt){
  PlayLayer::postUpdate(dt);
  auto& f=*m_fields.operator->();if(!m_player1)return;
  auto now=Clock::now();float elapsed=std::clamp(std::chrono::duration<float>(now-f.last).count(),0.f,.1f);f.last=now;
  if(!sandboxAvailable()&&f.armed){stopSandbox();}protectRun();updateFeed(elapsed);
#ifdef GEODE_IS_WINDOWS
  DWORD pid=0;GetWindowThreadProcessId(GetForegroundWindow(),&pid);bool foreground=pid==GetCurrentProcessId();
  auto held=[&](int key){return foreground&&(GetAsyncKeyState(key)&0x8000)!=0;};
  bool ctrl=held(VK_CONTROL),shift=held(VK_SHIFT),alt=held(VK_MENU);
  bool toggle=ctrl&&!shift&&!alt&&held(VK_F12);
  if(toggle&&!f.keys[14]){if(f.armed){stopSandbox();}else if(armSandbox()){say("Local test armed");}else say("Sandbox disabled");}f.keys[14]=toggle;
  auto user=dc::safeName(Mod::get()->getSettingValue<std::string>("host-username"));
  for(int i=0;i<14;i++){bool down=ctrl&&shift&&((i<12&&!alt&&held(VK_F1+i))||(i>=12&&alt&&held(VK_F1+i-12)));if(down&&!f.keys[i])enqueue(dc::catalog[i],user);f.keys[i]=down;}
  bool follow=ctrl&&alt&&!shift&&held(VK_F1);if(follow&&!f.keys[15])enqueue(E::Name,"sample_follower");f.keys[15]=follow;
  bool like=ctrl&&alt&&!shift&&held(VK_F2);if(like&&!f.keys[16]&&f.armed)addLikes(100);f.keys[16]=like;
#endif
  if(!f.armed||m_player1->m_isDead||f.deadCleared){if(f.hud)f.hud->setString(f.armed?"OFFLINE TEST | WAITING FOR ATTEMPT":"");return;}
  f.guard.tick(elapsed);if(!f.guard.ready()){if(f.hud)f.hud->setString("OFFLINE TEST | RESPAWN GRACE");return;}
  if(f.simulate){f.simLeft-=elapsed;if(f.simLeft<=0){f.simLeft=static_cast<float>(Mod::get()->getSettingValue<int64_t>("simulation-interval"));switch(f.simIndex++%7){case 0:enqueue(E::Name,"test_follower");break;case 1:addLikes(1000);break;case 2:enqueue(E::Mini,"test_alex");break;case 3:enqueue(E::Shield,"test_milo");break;case 4:enqueue(E::Cleanse,"test_sam");break;case 5:enqueue(E::Jump,"Catto");break;case 6:enqueue(E::Avatar,"test_jules");break;}}}
  f.queue.drain([&](dc::Event const& e){return m_player1&&!m_player1->m_isDead&&(e.effect!=E::Reverse||(!m_isPlatformer&&!m_gameState.m_isDualMode));},[&](dc::Event const& e){activate(e.effect,e.user,e.duration);},1);
  if(f.deadCleared||m_player1->m_isDead)return;
  engine.tick(elapsed);if(f.jumpHeld){f.jumpLeft-=elapsed;if(f.jumpLeft<=0)releaseJump();}sync(true);tickTags(elapsed);tickAvatar();f.noticeLeft=std::max(0.f,f.noticeLeft-elapsed);
  std::string line=f.normalUnranked?"Unranked":"";if(f.noticeLeft>0){if(!line.empty())line+=" | ";line+=f.notice;}
  for(auto const& slot:engine.slots)if(slot.active()){line+="\n";line+=slot.user+" | "+dc::name(slot.effect);if(slot.effect!=E::Shield)line+=" "+std::to_string(static_cast<int>(std::ceil(slot.left)))+"s";}
  
  if(f.hud&&line!=f.lastHud){f.lastHud=line;f.hud->setString(line.c_str());}
 }
};

namespace {
DashChaosPlay* sandboxPlay(){return active?static_cast<DashChaosPlay*>(active):nullptr;}
class ChaosPanel : public geode::Popup {
 CCLabelTTF* status=nullptr;
 CCMenu* controls=nullptr;
 void label(char const* text,float x,float y,float scale){textAt(m_mainLayer,text,scale*30.f,x,y,false,350);}
 void button(char const* title,int tag,float x,float y,float width=100.f){
  auto face=CCNode::create();face->setContentSize({width,18});auto bg=picture("button.png",width,18);if(bg){bg->setPosition({width/2,9});face->addChild(bg);}textAt(face,title,10,width/2,9,false,width-6);
  auto b=CCMenuItemSpriteExtra::create(face,this,menu_selector(ChaosPanel::onAction));b->setTag(tag);b->setPosition({x,y});controls->addChild(b);
 }
 void refresh(){if(!status)return;auto p=sandboxPlay();std::string text="OFFLINE | No LIVE connection";
  if(p){text+=p->sandboxArmed()?" | Armed":" | Disarmed";if(p->simulationRunning())text+=" | Simulating";text+=" | Queue "+std::to_string(p->pendingCount());text+=" | Likes "+std::to_string(p->simulatedLikes());}
  status->setString(text.c_str());}
 void onAction(CCObject* sender){auto node=static_cast<CCNode*>(sender);int tag=node->getTag();
  if(tag==100){geode::openSettingsPopup(Mod::get());return;}
  auto p=sandboxPlay();if(!p){FLAlertLayer::create("Dash Chaos","Enter a level, then open Dash Chaos from the pause menu. Use a local level copy for testing.","OK")->show();return;}
  if(tag==109){p->unlockSize();refresh();return;}
  if(tag==102){p->stopSandbox();refresh();return;}
  if(tag==104){p->simulateStream(false);refresh();return;}
  if(!p->armSandbox()){FLAlertLayer::create("Sandbox disabled","Enable the offline sandbox in settings. For normal-mode testing, open a local level from My Levels; public levels still require Practice Mode.","OK")->show();return;}
  if(tag>=0&&tag<static_cast<int>(dc::catalog.size()))p->enqueue(dc::catalog[tag],dc::safeName(Mod::get()->getSettingValue<std::string>("test-viewer")));
  else if(tag==103)p->simulateStream(true);
  else if(tag==105)p->enqueue(E::Name,"test_follower");
  else if(tag==106)p->addLikes(100);
  else if(tag==107)p->addLikes(1000);
  else if(tag==108)p->simulateBurst();
  refresh();
 }
 bool initPanel(){if(!Popup::init(370.f,260.f))return false;
  auto bg=picture("panel.png",370,260);if(bg){bg->setPosition({185,130});m_mainLayer->addChild(bg,0);}label("Dash Chaos",185,243,.60f);
  controls=CCMenu::create();controls->setPosition({0,0});m_mainLayer->addChild(controls,2);
  status=textAt(m_mainLayer," ",10,185,224,false,350);refresh();
  button("Settings / username",100,80,204,145);button("Arm",101,202,204,65);button("Disable",102,304,204,75);
  label("SIMULATED STREAM",185,181,.40f);
  button("Start",103,45,161,65);button("Stop",104,115,161,65);button("Follow",105,185,161,65);button("+100 likes",106,255,161,65);button("+1000",107,325,161,65);
  button("Event burst",108,116,140,110);button("Unlock size",109,253,140,110);
  label("INDIVIDUAL EFFECTS",185,119,.40f);
  for(unsigned i=0;i<dc::catalog.size();++i)button(dc::name(dc::catalog[i]),static_cast<int>(i),65.f+120.f*(i%3),100.f-19.f*(i/3),110.f);
  label("Resume to run events / offline test only",185,8,.25f);return true;
 }
public:
 static ChaosPanel* create(){auto p=new ChaosPanel();if(p->initPanel()){p->autorelease();return p;}delete p;return nullptr;}
};
void showChaosPanel(){if(auto p=ChaosPanel::create())p->show();}
void attachChaosButton(CCNode* owner,CCObject* target,SEL_MenuHandler action){
 auto size=CCDirector::sharedDirector()->getWinSize();auto menu=CCMenu::create();menu->setPosition({size.width-56.f,size.height-40.f});
 auto label=CCLabelTTF::create("Dash Chaos","Arial",12);if(!label)return;
 auto b=CCMenuItemSpriteExtra::create(label,target,action);menu->addChild(b);owner->addChild(menu,90);
}
}
class $modify(DashChaosMenu,MenuLayer){
 bool init(){if(!MenuLayer::init())return false;attachChaosButton(this,this,menu_selector(DashChaosMenu::onChaos));return true;}
 void onChaos(CCObject*){showChaosPanel();}
};
class $modify(DashChaosPause,PauseLayer){
 void customSetup(){PauseLayer::customSetup();attachChaosButton(this,this,menu_selector(DashChaosPause::onChaos));}
 void onChaos(CCObject*){showChaosPanel();}
};
