#include "textflag.h"

TEXT proc_pidinfo_trampoline<>(SB),NOSPLIT,$0-0
	JMP libc_proc_pidinfo(SB)
GLOBL ·procPIDInfoAddr(SB), RODATA, $8
DATA ·procPIDInfoAddr(SB)/8, $proc_pidinfo_trampoline<>(SB)

TEXT proc_pidfdinfo_trampoline<>(SB),NOSPLIT,$0-0
	JMP libc_proc_pidfdinfo(SB)
GLOBL ·procPIDFDInfoAddr(SB), RODATA, $8
DATA ·procPIDFDInfoAddr(SB)/8, $proc_pidfdinfo_trampoline<>(SB)
