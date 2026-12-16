import sqlite3
import unittest
from pathlib import Path

class QuotaTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.db.executescript(Path("cloudflare/schema.sql").read_text())
        self.now=self.db.execute("SELECT unixepoch()").fetchone()[0]
    def reserve(self,i,size=524288,days=1):
        self.db.execute("INSERT INTO reservations(id,token_hash,sha256,bytes,metadata,issued_at,upload_until,expires_at) VALUES(?,?,?,?,?,?,?,?)",
        (str(1000000000000000+i),format(i,"064x"),"a"*64,size,"{}",self.now,self.now+600,self.now+days*86400))
    def test_daily_cap(self):
        for i in range(200): self.reserve(i)
        with self.assertRaisesRegex(sqlite3.IntegrityError,"daily reservation quota"): self.reserve(200)
    def test_expiry(self):
        with self.assertRaisesRegex(sqlite3.IntegrityError,"invalid retention"): self.reserve(1,days=2)
    def test_claim_once(self):
        self.reserve(1)
        sql="UPDATE reservations SET state='claimed' WHERE id=? AND state='reserved' AND upload_until>unixepoch()"
        self.assertEqual(self.db.execute(sql,("1000000000000001",)).rowcount,1)
        self.assertEqual(self.db.execute(sql,("1000000000000001",)).rowcount,0)
    def test_expired_cannot_refresh(self):
        self.reserve(1)
        self.db.execute("UPDATE reservations SET state='published',expires_at=unixepoch()-1")
        sql="UPDATE reservations SET expires_at=unixepoch()+86400 WHERE id=? AND state='published' AND deleting=0 AND expires_at>unixepoch()"
        self.assertEqual(self.db.execute(sql,("1000000000000001",)).rowcount,0)
    def test_live_refresh(self):
        self.reserve(1)
        self.db.execute("UPDATE reservations SET state='published',expires_at=unixepoch()+30")
        sql="UPDATE reservations SET expires_at=unixepoch()+86400 WHERE id=? AND state='published' AND deleting=0 AND expires_at>unixepoch() RETURNING expires_at"
        self.assertGreaterEqual(self.db.execute(sql,("1000000000000001",)).fetchone()[0],self.now+86399)
    def test_size(self):
        with self.assertRaises(sqlite3.IntegrityError): self.reserve(1,size=524289)
