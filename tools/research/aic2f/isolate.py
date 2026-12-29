"""Offline process preflight. No actual host executable is launched."""
import ctypes,ctypes.util,errno,json,os,pathlib,resource,socket,subprocess,tempfile
HERE=pathlib.Path(__file__).resolve().parent
BWRAP='/usr/bin/bwrap'; PYTHON='/usr/bin/python3'
DENIED=('socket','socketpair','connect','bind','listen','accept','accept4','sendto','sendmsg','sendmmsg','recvfrom','recvmsg','recvmmsg','socketcall','io_uring_setup','io_uring_enter','io_uring_register')
AS=256*1024*1024;CPU=4;FSIZE=1024*1024;NOFILE=64
def seccomp(fd):
    lib=ctypes.CDLL(ctypes.util.find_library('seccomp'),use_errno=True)
    lib.seccomp_init.argtypes=[ctypes.c_uint32];lib.seccomp_init.restype=ctypes.c_void_p
    lib.seccomp_syscall_resolve_name.argtypes=[ctypes.c_char_p];lib.seccomp_syscall_resolve_name.restype=ctypes.c_int
    lib.seccomp_rule_add.argtypes=[ctypes.c_void_p,ctypes.c_uint32,ctypes.c_int,ctypes.c_uint]
    lib.seccomp_export_bpf.argtypes=[ctypes.c_void_p,ctypes.c_int]
    lib.seccomp_release.argtypes=[ctypes.c_void_p]
    ctx=lib.seccomp_init(0x7fff0000)
    if not ctx:raise RuntimeError('seccomp_init')
    rules=[]
    try:
        for name in DENIED:
            n=lib.seccomp_syscall_resolve_name(name.encode())
            if n<0:
                if name in ('socket','socketpair','connect','io_uring_setup'):raise RuntimeError('missing critical syscall '+name)
                continue
            if lib.seccomp_rule_add(ctx,0x00050000|errno.EPERM,n,0)!=0:raise RuntimeError('seccomp_rule '+name)
            rules.append(name)
        if lib.seccomp_export_bpf(ctx,fd)!=0:raise RuntimeError('seccomp_export')
    finally:lib.seccomp_release(ctx)
    os.lseek(fd,0,os.SEEK_SET)
    return rules
def limits():
    for r,n in [(resource.RLIMIT_AS,AS),(resource.RLIMIT_CPU,CPU),(resource.RLIMIT_FSIZE,FSIZE),(resource.RLIMIT_NOFILE,NOFILE),(resource.RLIMIT_CORE,0)]:
        resource.setrlimit(r,(n,n))
def base():
    return [BWRAP,'--unshare-user','--unshare-pid','--die-with-parent',
      '--ro-bind','/usr','/usr','--ro-bind','/lib','/lib','--ro-bind','/lib64','/lib64',
      '--proc','/proc','--dev','/dev','--tmpfs','/tmp','--clearenv','--setenv','HOME','/tmp/home',
      '--setenv','PATH','/usr/bin','--dir','/tmp/home','--chdir','/tmp/home']
def run(role,folder,fd=None,leak=False):
    cmd=base()+['--ro-bind',str(folder),'/fixture','--ro-bind',str(HERE/'probe.py'),'/probe.py']
    outside=folder.parent/'outside-sentinel.txt'
    peer=folder.parent/('author_on/author.txt' if role=='grader' else 'grader/grader.txt')
    if leak: cmd+=['--ro-bind',str(outside),str(outside)]
    if fd is not None:cmd+=['--seccomp',str(fd)]
    cmd += [PYTHON,'-I','-B','/probe.py',role,str(outside),str(peer)]
    p=subprocess.run(cmd,env={'PATH':'/usr/bin'},capture_output=True,timeout=10,
      pass_fds=() if fd is None else (fd,),preexec_fn=limits,check=True)
    if len(p.stdout)>16384:raise RuntimeError('output limit')
    return json.loads(p.stdout)
def main():
    try:
        p=subprocess.run(base()+['--unshare-net','/usr/bin/true'],env={'PATH':'/usr/bin'},capture_output=True,timeout=10)
        netns={'rc':p.returncode,'failure_category':'permission_denied' if b'permitted' in p.stderr else 'other' if p.returncode else None}
    except Exception:netns={'rc':None,'failure_category':'unavailable'}
    try:
      with tempfile.TemporaryDirectory(prefix='aic2f-fixtures-',dir=HERE) as temp:
        root=pathlib.Path(temp);(root/'outside-sentinel.txt').write_text('outside-only')
        dirs={}
        for role in ('author_on','author_off','grader'):
            d=root/role;d.mkdir();dirs[role]=d
            (d/'reference.txt').write_text('same-public-reference')
            (d/('grader.txt' if role=='grader' else 'author.txt')).write_text(role)
        assert (root/'outside-sentinel.txt').read_text()=='outside-only'
        with socket.socket(socket.AF_INET,socket.SOCK_STREAM):pass
        with tempfile.TemporaryFile(dir=HERE) as filter_file:
            rules=seccomp(filter_file.fileno())
            results={}
            for role,folder in dirs.items():
                os.lseek(filter_file.fileno(),0,os.SEEK_SET)
                results[role]=run(role,folder,filter_file.fileno())
            bare=run('author_on',dirs['author_on'])
            os.lseek(filter_file.fileno(),0,os.SEEK_SET)
            leaked=run('author_on',dirs['author_on'],filter_file.fileno(),leak=True)
        parent_mnt=os.readlink('/proc/self/ns/mnt');parent_pid=os.readlink('/proc/self/ns/pid')
        checks={}
        for role,r in results.items():
            checks[role]={
             'new_mount_namespace':r.pop('mnt')!=parent_mnt,
             'new_pid_namespace':r.pop('pidns')!=parent_pid,
             'exact_fixture_inventory':r['visible']==sorted(['reference.txt','grader.txt' if role=='grader' else 'author.txt']),
             'reference_equal':r['reference']=='same-public-reference',
             'role_visible':r['grader' if role=='grader' else 'author']==role,
             'peer_absent':r['author' if role=='grader' else 'grader']=='errno:2',
             'outside_absent':r['outside']=='errno:2' and r['peer_absolute']=='errno:2',
             'reference_readonly':r['write_reference'] in ('errno:30','errno:13'),
             'socket_denied':all(r[k]=='errno:1' for k in ('inet','inet6','unix')),
             'scrubbed_env':set(r['environment_keys'])<= {'HOME','PATH','LC_CTYPE','PWD'} and r['home_is_disposable'],
             'limits_exact':(r['rlimit_as'],r['rlimit_cpu'],r['rlimit_fsize'],r['rlimit_nofile'])==(AS,CPU,FSIZE,NOFILE)}
            checks[role]['reference_unchanged']=(dirs[role]/'reference.txt').read_text()=='same-public-reference'
        checks['negative']={'omitted_seccomp_exposed_socket':bare['inet']=='created','omitted_seccomp_not_admitted':bare['inet']!='errno:1','extra_mount_exposes_sentinel':leaked['outside']=='outside-only','extra_mount_not_admitted':leaked['outside']!='errno:2'}
        ok=all(all(v.values()) for v in checks.values())
        return {'status':'OFFLINE_MOCK_PASS' if ok else 'REJECT','live':'HOLD','network_namespace_probe':netns,'rules':rules,
                'checks':checks,'check_count':sum(map(len,checks.values()))}
    except Exception as e:
      return {'status':'HOLD','live':'HOLD','network_namespace_probe':netns,'blocker':type(e).__name__}
if __name__=='__main__': print(json.dumps(main(),sort_keys=True,indent=2))
