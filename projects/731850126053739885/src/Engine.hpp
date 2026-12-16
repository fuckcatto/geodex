#pragma once
#include <array>
#include <algorithm>
#include <string>
#include <string_view>
#include <random>
#include <vector>
#include <cmath>
#include <deque>
#include <unordered_set>
#include <cstdint>
#include <utility>
namespace dc {
enum class Effect { Jump, Mini, Giant, Flip, LowGravity, Reverse, Fast, Slow, Invisible, Shield, Noclip, Name, Cleanse, Chaos, Avatar };
enum class Group { Size, GravityDirection, GravityStrength, Direction, Speed, Visibility, Shield, Noclip, Count };
struct Slot { Effect effect=Effect::Mini; float left=0; std::string user; bool active() const {return left>0;} };
struct Definition {Effect effect; Group group; float duration; const char* title;};
inline constexpr std::array<Definition,10> timed{{
 {Effect::Mini,Group::Size,10,"Mini icon"},{Effect::Giant,Group::Size,10,"Giant icon (visual)"},
 {Effect::Flip,Group::GravityDirection,3,"Gravity flip"},{Effect::LowGravity,Group::GravityStrength,10,"Low gravity"},
 {Effect::Reverse,Group::Direction,5,"Reverse"},{Effect::Fast,Group::Speed,10,"Speed up"},
 {Effect::Slow,Group::Speed,10,"Speed down"},{Effect::Invisible,Group::Visibility,2,"Invisible icon"},
 {Effect::Shield,Group::Shield,3600,"Shield"},{Effect::Noclip,Group::Noclip,5,"Noclip"}
}};
inline constexpr std::array<Effect,15> catalog{{Effect::Jump,Effect::Mini,Effect::Giant,Effect::Flip,Effect::LowGravity,Effect::Reverse,Effect::Fast,Effect::Slow,Effect::Invisible,Effect::Shield,Effect::Noclip,Effect::Name,Effect::Cleanse,Effect::Chaos,Effect::Avatar}};
inline const Definition* definition(Effect e){for(auto const& d:timed)if(d.effect==e)return &d;return nullptr;}
inline const char* name(Effect e){if(auto d=definition(e))return d->title;switch(e){case Effect::Jump:return "Force jump";case Effect::Name:return "World text";case Effect::Cleanse:return "Cleanse";case Effect::Chaos:return "Chaos";case Effect::Avatar:return "Avatar takeover";default:return "Unknown";}}
// Keep the cause first and the resulting action second. A like that does not
// reach the milestone must not imply that a gameplay effect has fired.
inline std::string feedCount(int count){
 auto out=std::to_string(std::max(0,count));
 for(int i=static_cast<int>(out.size())-3;i>0;i-=3)out.insert(static_cast<std::size_t>(i),",");
 return out;
}
inline std::string feedText(Effect e,std::string_view kind,int count){
 if(e==Effect::Name)return "+ Followed - Name in level";
 if(kind=="likes")return "+ "+feedCount(count)+" likes";
 if(kind=="milestone")return feedCount(count)+" likes - Mini icon";
 if(kind=="rose")return feedCount(count)+"x Rose - "+name(e);
 if(e==Effect::Giant)return "Giant icon";
 return name(e);
}
struct Engine {
 std::array<Slot,static_cast<unsigned>(Group::Count)> slots{};
 Slot& at(Group g){return slots[static_cast<unsigned>(g)];} const Slot& at(Group g)const{return slots[static_cast<unsigned>(g)];}
 bool active(Group g)const{return at(g).active();}
 void portal(Group g){at(g)={};}
 void clear(){for(auto& s:slots)s={};}
 void cleanse(){for(auto g:{Group::Size,Group::GravityDirection,Group::GravityStrength,Group::Direction,Group::Speed,Group::Visibility})at(g)={};}
 bool apply(Effect e,std::string user,float duration=0){if(e==Effect::Cleanse){cleanse();return true;}auto d=definition(e);if(!d)return false;at(d->group)={e,duration>0?std::min(duration,120.f):d->duration,std::move(user)};return true;}
 void tick(float dt){if(!std::isfinite(dt)||dt<=0)return;for(auto& s:slots)if(s.active()&&s.effect!=Effect::Shield){s.left=std::max(0.f,s.left-dt);if(!s.active())s={};}}
 bool blockDeath(){if(active(Group::Noclip))return true;if(active(Group::Shield)){at(Group::Shield)={};return true;}return false;}
 template<class RNG> std::vector<Effect> chaos(RNG& rng,std::string const& user,bool reverseAllowed=true){std::array<Effect,6> choices{{Effect::Mini,Effect::Flip,Effect::LowGravity,Effect::Reverse,Effect::Fast,Effect::Invisible}};std::shuffle(choices.begin(),choices.end(),rng);std::vector<Effect> result;for(auto e:choices){if(e==Effect::Reverse&&!reverseAllowed)continue;apply(e,user);result.push_back(e);if(result.size()==3)break;}return result;}
};
// Bounded local test queue. A blocked event does not prevent other compatible
// events from running; older IDs are retained within a finite dedup window.
struct Event {std::uint64_t id; Effect effect; std::string user; float duration=0;};
enum class Enqueue {Accepted, Duplicate, Full};
class EventQueue {
 std::deque<Event> pending;
 std::deque<std::uint64_t> recent;
 std::unordered_set<std::uint64_t> seen;
public:
 static constexpr std::size_t capacity=128, dedupWindow=4096;
 Enqueue push(Event event){
  if(seen.count(event.id))return Enqueue::Duplicate;
  if(pending.size()>=capacity)return Enqueue::Full;
  seen.insert(event.id);recent.push_back(event.id);pending.push_back(std::move(event));
  if(recent.size()>dedupWindow){seen.erase(recent.front());recent.pop_front();}
  return Enqueue::Accepted;
 }
 template<class Ready,class Execute> void drain(Ready ready,Execute execute,std::size_t budget=8){
  while(budget){auto it=std::find_if(pending.begin(),pending.end(),ready);if(it==pending.end())break;
   Event event=std::move(*it);pending.erase(it);--budget;execute(event);
  }
 }
 template<class Predicate> std::size_t discard(Predicate predicate){auto before=pending.size();pending.erase(std::remove_if(pending.begin(),pending.end(),predicate),pending.end());return before-pending.size();}
 std::size_t size()const{return pending.size();}
 void clear(){pending.clear();}
};
struct RespawnGuard {
 float grace=1.5f, age=0.f; unsigned quickSizeDeaths=0; bool sizeLocked=false;
 void tick(float dt){if(std::isfinite(dt)&&dt>0){grace=std::max(0.f,grace-dt);age+=dt;}}
 void death(bool sizeActive){if(sizeActive&&age<4.f){if(quickSizeDeaths<2)++quickSizeDeaths;if(quickSizeDeaths>=2)sizeLocked=true;}else quickSizeDeaths=0;grace=1.5f;age=0.f;}
 void reset(){grace=1.5f;age=0.f;}
 bool ready()const{return grace<=0.f;}
 void unlock(){quickSizeDeaths=0;sizeLocked=false;}
};
inline std::string safeName(std::string_view input){std::string out;for(unsigned char c:input){if(out.size()==24)break;if((c>='a'&&c<='z')||(c>='A'&&c<='Z')||(c>='0'&&c<='9')||c=='_'||c=='.')out+=static_cast<char>(c);}return out.empty()?"viewer":out;}
// Observe native changes before reapplying an override. A native write of the
// exact same value as our override cannot be distinguished by sampling.
template<class T> struct Baseline {
 bool applied=false; T intended{},last{};
 T observe(T actual){if(!applied||actual!=last)intended=actual;return intended;}
 bool nativeChange(T actual)const{return applied&&actual!=last;}
 void record(T value){last=value;applied=true;}
 void reset(){applied=false;}
};
}
