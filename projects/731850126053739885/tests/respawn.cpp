#include "../src/Engine.hpp"
#include <cassert>
#include <iostream>
using namespace dc;
int main(){
 RespawnGuard g; assert(!g.ready());g.tick(1.5f);assert(g.ready());g.death(true);assert(!g.ready()&&!g.sizeLocked);g.reset();g.tick(2.f);g.death(true);assert(g.sizeLocked&&!g.ready());g.reset();assert(g.sizeLocked);g.unlock();assert(!g.sizeLocked);g.tick(5.f);g.death(true);assert(!g.sizeLocked);
 RespawnGuard alternating; alternating.death(true);alternating.death(false);alternating.death(true);assert(!alternating.sizeLocked);alternating.death(true);assert(alternating.sizeLocked);alternating.death(false);assert(alternating.sizeLocked);alternating.unlock();assert(!alternating.sizeLocked);alternating.reset();assert(!alternating.ready());
 EventQueue q; q.push({1,Effect::Mini,"one"});q.push({2,Effect::Giant,"two"});q.push({3,Effect::Name,"three"});unsigned n=0;q.drain([](auto const&){return true;},[&](auto const& e){++n;if(e.effect==Effect::Mini)q.discard([](auto const& v){return v.effect==Effect::Giant;});});assert(n==2&&q.size()==0);
 std::cout<<"PASS: respawn delay, repeated size death lock, manual unlock, safe queue discard during callback\n";
}
