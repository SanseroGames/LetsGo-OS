package kernel

import (
	"debug/elf"
	"syscall"
	"unsafe"

	"github.com/sanserogames/letsgo-os/kernel/log"
	"github.com/sanserogames/letsgo-os/kernel/mm"
	"github.com/sanserogames/letsgo-os/kernel/multiboot"
	"github.com/sanserogames/letsgo-os/kernel/utils"
)

type auxVecEntry struct {
	Type  uint32
	Value uint32
}

const (
	AT_NULL     = 0  /* end of vector */
	AT_IGNORE   = 1  /* entry should be ignored */
	AT_EXECFD   = 2  /* file descriptor of program */
	AT_PHDR     = 3  /* program headers for program */
	AT_PHENT    = 4  /* size of program header entry */
	AT_PHNUM    = 5  /* number of program headers */
	AT_PAGESZ   = 6  /* system page size */
	AT_BASE     = 7  /* base address of interpreter */
	AT_FLAGS    = 8  /* flags */
	AT_ENTRY    = 9  /* entry point of program */
	AT_NOTELF   = 10 /* program is not ELF */
	AT_UID      = 11 /* real uid */
	AT_EUID     = 12 /* effective uid */
	AT_GID      = 13 /* real gid */
	AT_EGID     = 14 /* effective gid */
	AT_PLATFORM = 15 /* string identifying CPU for optimizations */
	AT_HWCAP    = 16 /* arch dependent hints at CPU capabilities */
	AT_CLKTCK   = 17 /* frequency at which times() increments */
	/* values 18 through 22 are reserved */
	AT_SECURE        = 23 /* secure mode boolean */
	AT_BASE_PLATFORM = 24 /* string identifying real platform, may
	 * differ from AT_PLATFORM. */
	AT_RANDOM = 25 /* address of 16 random bytes */
	AT_HWCAP2 = 26 /* extension of AT_HWCAP */

	AT_EXECFN = 31 /* filename of program */
)

func LoadAuxVector(buf []auxVecEntry, elfHdr *elf.Header32, loadAddr uintptr) int {
	//NEW_AUX_ENT(AT_HWCAP, ELF_HWCAP);
	start := 0
	buf[start].Type = AT_PAGESZ
	buf[start].Value = mm.PAGE_SIZE
	start++
	buf[start].Type = AT_UID
	buf[start].Value = 0
	start++
	buf[start].Type = AT_GID
	buf[start].Value = 0
	start++
	buf[start].Type = AT_EUID
	buf[start].Value = 0
	start++
	buf[start].Type = AT_EGID
	buf[start].Value = 0
	start++
	buf[start].Type = AT_ENTRY
	buf[start].Value = elfHdr.Entry
	start++
	buf[start].Type = AT_PHDR
	buf[start].Value = uint32(loadAddr) + elfHdr.Phoff
	start++
	buf[start].Type = AT_PHENT
	buf[start].Value = uint32(elfHdr.Phentsize)
	start++
	buf[start].Type = AT_PHNUM
	buf[start].Value = uint32(elfHdr.Phnum)
	start++
	buf[start].Type = AT_RANDOM
	buf[start].Value = uint32(loadAddr) // Currently just pointing somewhere. don't care about security
	start++
	buf[start].Type = AT_NULL
	buf[start].Value = 0
	start++

	//NEW_AUX_ENT(AT_CLKTCK, CLOCKS_PER_SEC);
	//NEW_AUX_ENT(AT_PHDR, load_addr + exec->e_phoff);
	//NEW_AUX_ENT(AT_PHENT, sizeof(struct elf_phdr));
	//NEW_AUX_ENT(AT_PHNUM, exec->e_phnum);
	//NEW_AUX_ENT(AT_BASE, interp_load_addr);
	//if (bprm->interp_flags & BINPRM_FLAGS_PRESERVE_ARGV0)
	//flags |= AT_FLAGS_PRESERVE_ARGV0;
	//NEW_AUX_ENT(AT_FLAGS, flags);
	//NEW_AUX_ENT(AT_ENTRY, e_entry);
	//NEW_AUX_ENT(AT_UID, from_kuid_munged(cred->user_ns, cred->uid));
	//NEW_AUX_ENT(AT_EUID, from_kuid_munged(cred->user_ns, cred->euid));
	//NEW_AUX_ENT(AT_GID, from_kgid_munged(cred->user_ns, cred->gid));
	//NEW_AUX_ENT(AT_EGID, from_kgid_munged(cred->user_ns, cred->egid));
	//NEW_AUX_ENT(AT_SECURE, bprm->secureexec);
	//NEW_AUX_ENT(AT_RANDOM, (elf_addr_t)(unsigned long)u_rand_bytes);
	//#ifdef ELF_HWCAP2
	//NEW_AUX_ENT(AT_HWCAP2, ELF_HWCAP2);
	//#endif
	//NEW_AUX_ENT(AT_EXECFN, bprm->exec);
	//if (k_platform) {
	//	NEW_AUX_ENT(AT_PLATFORM,
	//		    (elf_addr_t)(unsigned long)u_platform);
	//}
	//if (k_base_platform) {
	//	NEW_AUX_ENT(AT_BASE_PLATFORM,
	//		    (elf_addr_t)(unsigned long)u_base_platform);
	//}
	//if (bprm->have_execfd) {
	//	NEW_AUX_ENT(AT_EXECFD, bprm->execfd);
	//}
	return start
}

func FindMultibootModule(multibootModuleName string) (*multiboot.MultibootModule, syscall.Errno) {
	for idx, loadedModule := range LoadedModules {
		if loadedModule.Cmdline() == multibootModuleName {
			return &LoadedModules[idx], ESUCCESS
		}
	}
	return nil, syscall.ENOENT
}

func FindMultibootModuleUsr(multibootModuleName uintptr) (*multiboot.MultibootModule, syscall.Errno) {
	// Since we have no filesystem, I expect module names not to be that long. Just load it into a buffer so I can string compare
	var buf [100]byte
	idx := 0
	for value, err := range CurrentDomain.MemorySpace.IterateUserSpace(multibootModuleName) {
		if err != ESUCCESS {
			return nil, err
		}
		buf[idx] = value
		if value == 0 {
			break
		}
		idx++
		if idx == len(buf) {
			return nil, syscall.ENAMETOOLONG
		}
	}
	return FindMultibootModule(unsafe.String(&buf[0], idx))
}

func LoadElfFile(module *multiboot.MultibootModule, space *mm.MemSpace) (*elf.Header32, uintptr, uintptr, syscall.Errno) {
	if module == nil {
		log.KErrorLn("[ELF] Unknown module")
		return nil, 0, 0, syscall.ENOENT
	}

	moduleLen := int(module.End - module.Start)
	// catch weird things...
	if moduleLen < 4 {
		return nil, 0, 0, syscall.ENOEXEC
	}
	elfData := utils.UIntToSlice[byte](uintptr(module.Start), moduleLen)

	// Test if really elf file
	if elfData[0] != 0x7f || elfData[1] != 'E' || elfData[2] != 'L' || elfData[3] != 'F' {
		log.KErrorLn("[ELF] Module '", module.Cmdline(), "' is not a ELF file")
		return nil, 0, 0, syscall.ENOEXEC
	}

	elfHeader := utils.UIntToPointer[elf.Header32](uintptr(module.Start))

	progHeaders := unsafe.Slice((*elf.Prog32)(unsafe.Add(unsafe.Pointer(uintptr(module.Start)), elfHeader.Phoff)), elfHeader.Phnum)

	baseAddr := uintptr(0xffffffff)
	topAddr := uint32(0)
	for _, header := range progHeaders {
		if header.Type == uint32(elf.PT_LOAD) {
			if uintptr(header.Vaddr) < baseAddr {
				baseAddr = uintptr(header.Vaddr)
			}
			localTop := uint32(0)
			contents := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(uintptr(module.Start)), header.Off)), header.Filesz)

			offset := header.Vaddr & (mm.PAGE_SIZE - 1)
			start := uint32(0)
			if offset != 0 {
				target := mm.AllocPage()
				target.Clear()

				end := int(mm.PAGE_SIZE - offset)
				if end > len(contents) {
					end = len(contents)
				}
				copy(target[offset:mm.PAGE_SIZE], contents[0:end])
				space.MapPage(target.Address(), uintptr(header.Vaddr&^(mm.PAGE_SIZE-1)), mm.PAGE_RW|mm.PAGE_PERM_USER)
				localTop = header.Vaddr&^(mm.PAGE_SIZE-1) + mm.PAGE_SIZE
				start = mm.PAGE_SIZE - offset
			}
			for i := start; i < header.Filesz; i += mm.PAGE_SIZE {
				target := mm.AllocPage()
				target.Clear()

				end := int(i + mm.PAGE_SIZE)
				if end > len(contents) {
					end = len(contents)
				}
				copy(target, contents[i:end])
				// Currently don't care about write protecton of code
				space.MapPage(target.Address(), uintptr(header.Vaddr+i), mm.PAGE_RW|mm.PAGE_PERM_USER)
				localTop = header.Vaddr + i + mm.PAGE_SIZE
			}
			if header.Filesz < header.Memsz {
				for i := localTop; i < header.Vaddr+header.Memsz; i += mm.PAGE_SIZE {
					p := mm.AllocPage()
					p.Clear()
					space.MapPage(p.Address(), uintptr(i), mm.PAGE_RW|mm.PAGE_PERM_USER)
					localTop = i + mm.PAGE_SIZE
				}
			}
			if localTop > topAddr {
				topAddr = localTop
			}

		}
	}
	return elfHeader, baseAddr, uintptr(topAddr), ESUCCESS

}
