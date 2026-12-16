#include "../src/Engine.hpp"
#include <cassert>
#include <iostream>
#include <set>
using namespace dc;
int main(){
 EventQueue q; Engine e; std::vector<std::uint64_t> ran;
 assert(q.push({1,Effect::Reverse,"a"})==Enqueue::Accepted);
 assert(q.push({1,Effect::Reverse,"a"})==Enqueue::Duplicate);
 assert(q.push({2,Effect::Mini,"b"})==Enqueue::Accepted);
 auto run=[&](Event const& v){ran.push_back(v.id);e.apply(v.effect,v.user,v.duration);};
 q.drain([](Event const&){return false;},run);assert(q.size()==2&&ran.empty());
 q.drain([](Event const& v){return v.effect!=Effect::Reverse;},run);assert(q.size()==1&&ran==std::vector<std::uint64_t>{2});
 e.clear();assert(q.size()==1);q.drain([](Event const&){return true;},run);assert(q.size()==0&&ran.back()==1);
 assert(q.push({2,Effect::Mini,"b"})==Enqueue::Duplicate);
 e.apply(Effect::Mini,"a");e.tick(4);e.apply(Effect::Mini,"b");assert(e.at(Group::Size).left==10);e.apply(Effect::Fast,"c");e.portal(Group::Size);assert(!e.active(Group::Size)&&e.active(Group::Speed));
 std::mt19937 rng(73);for(int i=0;i<10000;i++){e.clear();auto v=e.chaos(rng,"test",false);assert(v.size()==3&&std::set<Effect>(v.begin(),v.end()).size()==3);assert(!e.active(Group::Direction));}
 for(unsigned i=10;i<10+EventQueue::capacity;i++)assert(q.push({i,Effect::Mini,"x"})==Enqueue::Accepted);
 assert(q.push({999,Effect::Mini,"x"})==Enqueue::Full);q.drain([](Event const&){return true;},run,8);assert(q.size()==EventQueue::capacity-8);assert(q.push({999,Effect::Mini,"x"})==Enqueue::Accepted);q.clear();assert(q.size()==0);
 std::cout<<"PASS: bounded queue, deduplication, blocked-event bypass, death survival, refresh, portal group cancellation, 10000 compatibility-aware chaos trials, drain budget\n";
}
