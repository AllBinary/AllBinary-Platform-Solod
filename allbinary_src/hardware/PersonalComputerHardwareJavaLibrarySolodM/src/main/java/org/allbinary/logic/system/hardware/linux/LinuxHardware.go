//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.system.hardware.linux
// jclass LinuxHardware extends Object implements HardwareInterface
// jfield LinuxHardware logUtil commonStrings componentInterfaceVector videoInterfaceVector hardDriveControllerInterfaceVector cpuInterfaceVector usbInterfaceVector ethernetInterfaceVector multimediaInterfaceVector fireWireInterfaceVector bridgeInterfaceVector hardDriveInterfaceVector macInterfaceVector monitorInterfaceVector NAME MINHARDWARE
var LinuxHardware__sinit int64 = 0
var LinuxHardware__sv_PCIFILE int64 = 0
func LinuxHardware__sget_PCIFILE() int64 {
	LinuxHardware__clinit()
	return LinuxHardware__sv_PCIFILE
	return 0
}
func LinuxHardware__sset_PCIFILE(v int64) int64 {
	LinuxHardware__clinit()
	LinuxHardware__sv_PCIFILE = v
	return v
	return 0
}
func LinuxHardware__clinit() int64 {
	if (LinuxHardware__sinit != 0) {
		return 0
	}
	LinuxHardware__sinit = 1
	Object__clinit()
	LinuxHardware__sv_PCIFILE = jr_literal(&jls_5b41d067ad80, "/proc/pci")
	return 0
	return 0
}
func LinuxHardware__initFields(this int64) int64 {
	LinuxHardware__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LinuxHardware__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LinuxHardware__uset_NAME(this, jr_literal(&jls_286271d824d9, "Linux Hardware Profile"))
	if (jexc != 0) {
		return 0
	}
	LinuxHardware__uset_MINHARDWARE(this, 5)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinuxHardware__init_1(this int64, p_path int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LinuxHardware__initFields(this)
	jm_init_1__hS(this, l_path)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinuxHardware__new_1(p_path int64) int64 {
	LinuxHardware__clinit()
	var this int64 = jnew(jcid_LinuxHardware, jsize_LinuxHardware)
	_ = this
	LinuxHardware__init_1(this, p_path)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LinuxHardware__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LinuxHardware__initFields(this)
	jm_init_1__hS(this, LinuxHardware__uget_PCIFILE(this))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(LinuxHardware__uget_componentInterfaceVector(this)) < LinuxHardware__uget_MINHARDWARE(this)))) {
		jthrow(Exception__new_1(jr_literal(&jls_1b4dabdf8574, "Not Enough Data For A Valid License On Linux")))
		if (jexc != 0) {
			return 0
		}
	}
	var l_cpu int64 = Cpu__new_0()
	_ = l_cpu
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_cpu != 0))) {
		jm_add_1__hO(LinuxHardware__uget_cpuInterfaceVector(this), l_cpu)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(LinuxHardware__uget_componentInterfaceVector(this), l_cpu)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OS(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(LinuxHardware__uget_logUtil(this), jr_concat(jr_literal(&jls_35214612508e, "Hardware Data: "), jm_toString_0(this)), this, jgetf_CONSTRUCTOR(LinuxHardware__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func LinuxHardware__new_0() int64 {
	LinuxHardware__clinit()
	var this int64 = jnew(jcid_LinuxHardware, jsize_LinuxHardware)
	_ = this
	LinuxHardware__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LinuxHardware__m_init_1__pS(this int64, p_filePath int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	var l_lineNumberReader int64 = 0
	_ = l_lineNumberReader
	for {
		jm_init_2__hOS(this, l_lineNumberReader, l_filePath)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(LinuxHardware__uget_logUtil(this), jr_concat(jr_literal(&jls_35214612508e, "Hardware Data: "), jm_toString_0(this)), this, jgetf_CONSTRUCTOR(LinuxHardware__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinuxHardware__m_init_2__pOS(this int64, p_lineNumberReader int64, p_filePath int64) int64 {
	var l_lineNumberReader int64 = p_lineNumberReader
	_ = l_lineNumberReader
	var l_filePath int64 = p_filePath
	_ = l_filePath
	for {
		LinuxHardware__uset_componentInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_videoInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_hardDriveControllerInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_cpuInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_usbInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_ethernetInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_multimediaInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_fireWireInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_bridgeInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_hardDriveInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_macInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		LinuxHardware__uset_monitorInterfaceVector(this, BasicArrayListD__new_0())
		if (jexc != 0) {
			break
		}
		var l_pciFile int64 = FileReader__new_1(l_filePath)
		_ = l_pciFile
		if (jexc != 0) {
			break
		}
		l_lineNumberReader = LineNumberReader__new_1(l_pciFile)
		if (jexc != 0) {
			break
		}
		if jt(jb((l_lineNumberReader == 0))) {
			var l_fileVector int64 = jm_search_2__hSU(SubDirectory__s_getInstance_0(), l_filePath, AbFile__s_createAbFile_1__hS(jgetf_PATH_START(FilePathData__s_getInstance_0())))
			_ = l_fileVector
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_isEmpty_0(l_fileVector))) {
				var l_file int64 = jm_get_1__hI(l_fileVector, 0)
				_ = l_file
				if (jexc != 0) {
					break
				}
				l_lineNumberReader = LineNumberReader__new_1(FileReader__new_1(jm_getPath_0(l_file)))
				if (jexc != 0) {
					break
				}
			}
			if jt(jb((l_lineNumberReader == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_eadcceb2681c, "No Linux File Data")))
				if (jexc != 0) {
					break
				}
			}
		}
		if jt(jb((l_lineNumberReader != 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OS(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(LinuxHardware__uget_logUtil(this), jr_literal(&jls_c347384a67e7, "PCI File Found"), this, jgetf_CONSTRUCTOR(LinuxHardware__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			var l_nextLine int64 = jm_readLine_0(l_lineNumberReader)
			_ = l_nextLine
			if (jexc != 0) {
				break
			}
			for jt(jb((l_nextLine != 0))) {
				if jt(jm_isNextHardware_1__hS(this, l_nextLine)) {
					break
				}
				l_nextLine = jm_readLine_0(l_lineNumberReader)
				if (jexc != 0) {
					break
				}
			}
			if (jexc != 0) {
				break
			}
			for jt(jm_isNextHardware_1__hS(this, l_nextLine)) {
				var l_componentData int64 = StringMaker__new_0()
				_ = l_componentData
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OS(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(LinuxHardware__uget_logUtil(this), jr_concat(jr_literal(&jls_6a85250fd838, "Found Hardware Device: "), jr_strOfLong(jm_size_0(LinuxHardware__uget_componentInterfaceVector(this)))), this, jgetf_CONSTRUCTOR(LinuxHardware__uget_commonStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				jm_append_1__hS(l_componentData, l_nextLine)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_componentData, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				l_nextLine = jm_readLine_0(l_lineNumberReader)
				if (jexc != 0) {
					break
				}
				var l_componentType int64 = jm_getComponentType_1__hS(PCComponentFactory__s_getInstance_0(), l_nextLine)
				_ = l_componentType
				if (jexc != 0) {
					break
				}
				for jt(1) {
					jm_append_1__hS(l_componentData, l_nextLine)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_componentData, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
					if (jexc != 0) {
						break
					}
					l_nextLine = jm_readLine_0(l_lineNumberReader)
					if (jexc != 0) {
						break
					}
					if jt(jb((jt(jb((l_nextLine == 0))) || jt(jm_isNextHardware_1__hS(this, l_nextLine))))) {
						break
					}
				}
				if (jexc != 0) {
					break
				}
				var l_componentInterface int64 = jm_getInstance_2__hSS(PCComponentFactory__s_getInstance_0(), l_componentType, jm_toString_0(l_componentData))
				_ = l_componentInterface
				if (jexc != 0) {
					break
				}
				if jt(jb((l_componentInterface != 0))) {
					jm_add_1__hO(LinuxHardware__uget_componentInterfaceVector(this), l_componentInterface)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OS(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(LinuxHardware__uget_logUtil(this), jr_literal(&jls_b22deff56a34, "Could not load PCI File"), this, jgetf_CONSTRUCTOR(LinuxHardware__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
		}
		jm_close_0(l_lineNumberReader)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N91296 int64 = jexc
		_ = jsave_N91296
		jexc = 0
		if jt(jb((l_lineNumberReader != 0))) {
			jm_close_0(l_lineNumberReader)
			if (jexc != 0) {
				return 0
			}
		}
		if (jexc == 0) {
			jexc = jsave_N91296
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LinuxHardware__m_getMultimedia_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_multimediaInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getBridge_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_bridgeInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getCpu_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_cpuInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getEthernet_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_ethernetInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getFireWire_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_fireWireInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getHardDriveController_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_hardDriveControllerInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getHardDrive_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_hardDriveInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getMachineAccessControlAddress_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_macInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getMonitor_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_monitorInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getUsb_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_usbInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getVideo_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_videoInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_getComponent_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(LinuxHardware__uget_componentInterfaceVector(this), l_index)
	return 0
	return 0
}
func LinuxHardware__m_toString_0(this int64) int64 {
	var l_hardwareBuffer int64 = StringMaker__new_0()
	_ = l_hardwareBuffer
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(LinuxHardware__uget_componentInterfaceVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N94618 bool = true
		_ = jfirst_N94618
		for {
			if (!jfirst_N94618) {
				l_index = ji((l_index + 1))
			}
			jfirst_N94618 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_componentInterface int64 = jm_get_1__hI(LinuxHardware__uget_componentInterfaceVector(this), l_index)
			_ = l_componentInterface
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_hardwareBuffer, jr_literal(&jls_d16216e23ea2, "Component "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_hardwareBuffer, l_index)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_hardwareBuffer, jr_literal(&jls_6cb3462a99dc, ": \x0a"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_hardwareBuffer, jm_toString_0(l_componentInterface))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_hardwareBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_hardwareBuffer)
	return 0
	return 0
}
func LinuxHardware__m_compareTo_1__pO(this int64, p_hardwareInterface int64) int64 {
	var l_hardwareInterface int64 = p_hardwareInterface
	_ = l_hardwareInterface
	return 1
	return 0
	return 0
}
func LinuxHardware__m_difference_1__pO(this int64, p_hardwareInterface int64) int64 {
	var l_hardwareInterface int64 = p_hardwareInterface
	_ = l_hardwareInterface
	return jgetf_NULL_TABLE(StdUtil__s_getInstance_0())
	return 0
	return 0
}
func LinuxHardware__m_isNextHardware_1__pS(this int64, p_nextLine int64) int64 {
	var l_nextLine int64 = p_nextLine
	_ = l_nextLine
	if jt(jb((l_nextLine != 0))) {
		var l_index int64 = jm_indexOf_1__hS(l_nextLine, jr_literal(&jls_09c7ed1c2ab3, "Bus"))
		_ = l_index
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jb((l_index >= 0))) && jt(jb((l_index < 4)))))) {
			return 1
		}
	}
	return 0
	return 0
	return 0
}
var jls_5b41d067ad80 int64 = 0
var jls_286271d824d9 int64 = 0
var jls_1b4dabdf8574 int64 = 0
var jls_35214612508e int64 = 0
var jls_eadcceb2681c int64 = 0
var jls_c347384a67e7 int64 = 0
var jls_6a85250fd838 int64 = 0
var jls_b22deff56a34 int64 = 0
var jls_d16216e23ea2 int64 = 0
var jls_6cb3462a99dc int64 = 0
var jls_09c7ed1c2ab3 int64 = 0

