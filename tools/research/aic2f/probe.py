"""Synthetic worker: no real host, model, credentials, or external traffic."""
import json,os,resource,socket,sys
def test_read(path):
    try:
        with open(path,"rb") as f: return f.read().decode()
    except OSError as e: return 'errno:'+str(e.errno)
def test_write(path):
    try:
        with open(path,"wb") as f: f.write(b'altered')
        return 'wrote'
    except OSError as e: return 'errno:'+str(e.errno)
def test_socket(family):
    try:
        s=socket.socket(family,socket.SOCK_STREAM);s.close()
        return 'created'
    except OSError as e:return 'errno:'+str(e.errno)
role=sys.argv[1]
p={'role':role,'visible':sorted(os.listdir('/fixture')),
   'reference':test_read('/fixture/reference.txt'),
   'author':test_read('/fixture/author.txt'),
   'grader':test_read('/fixture/grader.txt'),
   'outside':test_read(sys.argv[2]),
   'peer_absolute':test_read(sys.argv[3]),
   'write_reference':test_write('/fixture/reference.txt'),
   'inet':test_socket(socket.AF_INET),'inet6':test_socket(socket.AF_INET6),
   'unix':test_socket(socket.AF_UNIX),
   'home_is_disposable':os.environ.get('HOME')=='/tmp/home' and os.environ.get('PWD')=='/tmp/home' and os.getcwd()=='/tmp/home',
   'environment_keys':sorted(os.environ),
   'mnt':os.readlink('/proc/self/ns/mnt'),
   'pidns':os.readlink('/proc/self/ns/pid'),
   'rlimit_as':resource.getrlimit(resource.RLIMIT_AS)[0],
   'rlimit_cpu':resource.getrlimit(resource.RLIMIT_CPU)[0],
   'rlimit_fsize':resource.getrlimit(resource.RLIMIT_FSIZE)[0],
   'rlimit_nofile':resource.getrlimit(resource.RLIMIT_NOFILE)[0]}
print(json.dumps(p,sort_keys=True))
