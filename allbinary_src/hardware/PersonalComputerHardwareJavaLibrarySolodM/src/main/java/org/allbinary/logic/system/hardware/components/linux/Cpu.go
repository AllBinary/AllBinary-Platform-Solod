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
// jpackage org.allbinary.logic.system.hardware.components.linux
// jclass Cpu extends Object implements CpuInterface HardwareComponentInterface
// jfield Cpu logUtil commonStrings CPUFILE cpuHashMap
var Cpu__sinit int64 = 0
func Cpu__clinit() int64 {
	if (Cpu__sinit != 0) {
		return 0
	}
	Cpu__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func Cpu__initFields(this int64) int64 {
	Cpu__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Cpu__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	Cpu__uset_CPUFILE(this, jr_literal(&jls_a2b50cea2ab7, "/proc/cpuinfo"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Cpu__init_1(this int64, p_filePath int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Cpu__initFields(this)
	jm_init_1__hS(this, l_filePath)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Cpu__new_1(p_filePath int64) int64 {
	Cpu__clinit()
	var this int64 = jnew(jcid_Cpu, jsize_Cpu)
	_ = this
	Cpu__init_1(this, p_filePath)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Cpu__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Cpu__initFields(this)
	jm_init_1__hS(this, Cpu__uget_CPUFILE(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Cpu__new_0() int64 {
	Cpu__clinit()
	var this int64 = jnew(jcid_Cpu, jsize_Cpu)
	_ = this
	Cpu__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Cpu__m_init_1__pS(this int64, p_filePath int64) int64 {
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
			jm_put_4__hSOSU(Cpu__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_8d441d468e66, "Cpu Data: ")), jm_toString_0(this))), this, jgetf_CONSTRUCTOR(Cpu__uget_commonStrings(this)), l_e)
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
func Cpu__m_init_2__pOS(this int64, p_lineNumberReader int64, p_filePath int64) int64 {
	var l_lineNumberReader int64 = p_lineNumberReader
	_ = l_lineNumberReader
	var l_filePath int64 = p_filePath
	_ = l_filePath
	for {
		var l_fileReader int64 = FileReader__new_1(l_filePath)
		_ = l_fileReader
		if (jexc != 0) {
			break
		}
		l_lineNumberReader = LineNumberReader__new_1(l_fileReader)
		if (jexc != 0) {
			break
		}
		Cpu__uset_cpuHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		if jt(jb((l_lineNumberReader == 0))) {
			var l_fileVector int64 = jm_search_2__hSU(SubDirectory__s_getInstance_0(), l_filePath, AbFile__s_createAbFile_1__hS(jgetf_PATH_START(FilePathData__s_getInstance_0())))
			_ = l_fileVector
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_OS(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(Cpu__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_e25474ab3adc, "Cpu File BasicArrayList Size: ")), jm_size_0(l_fileVector))), this, jgetf_CONSTRUCTOR(Cpu__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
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
		}
		if jt(jb((l_lineNumberReader != 0))) {
			var l_nextLine int64 = jm_readLine_0(l_lineNumberReader)
			_ = l_nextLine
			if (jexc != 0) {
				break
			}
			for jt(jb((l_nextLine != 0))) {
				var l_index int64 = String__m_indexOfChar_1(l_nextLine, 58)
				_ = l_index
				if (jexc != 0) {
					break
				}
				if jt(jb((l_index >= 0))) {
					var l_key int64 = jm_substring_2__hII(l_nextLine, 0, l_index)
					_ = l_key
					if (jexc != 0) {
						break
					}
					var l_valueIndex int64 = ji((l_index + 1))
					_ = l_valueIndex
					var l_value int64 = jm_substring_2__hII(l_nextLine, l_valueIndex, jm_length_0(l_nextLine))
					_ = l_value
					if (jexc != 0) {
						break
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_PROCESSOR())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_PROCESSOR(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_VENDORID())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_VENDORID(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_CPUFAMILY())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_CPUFAMILY(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_MODEL())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_MODEL(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_MODELNAME())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_MODELNAME(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_STEPPING())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_STEPPING(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_CPUMHZ())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_CPUMHZ(), l_value)
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_indexOf_1__hS(l_key, jm_toString_0(CpuInfo__sget_CACHESIZE())) >= 0))) {
						jm_put_2__hUS(Cpu__uget_cpuHashMap(this), CpuInfo__sget_CACHESIZE(), l_value)
						if (jexc != 0) {
							break
						}
					}
				}
				l_nextLine = jm_readLine_0(l_lineNumberReader)
				if (jexc != 0) {
					break
				}
			}
			if (jexc != 0) {
				break
			}
		}
		break
	}
	{
		var jsave_N89439 int64 = jexc
		_ = jsave_N89439
		jexc = 0
		if jt(jb((l_lineNumberReader != 0))) {
			jm_close_0(l_lineNumberReader)
			if (jexc != 0) {
				return 0
			}
		}
		if (jexc == 0) {
			jexc = jsave_N89439
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Cpu__m_getProcessor_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_PROCESSOR())
	return 0
	return 0
}
func Cpu__m_getVendorId_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_VENDORID())
	return 0
	return 0
}
func Cpu__m_getCpuFamily_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_CPUFAMILY())
	return 0
	return 0
}
func Cpu__m_getModel_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_MODEL())
	return 0
	return 0
}
func Cpu__m_getModelName_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_MODELNAME())
	return 0
	return 0
}
func Cpu__m_getStepping_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_STEPPING())
	return 0
	return 0
}
func Cpu__m_getCpuSpeed_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_CPUMHZ())
	return 0
	return 0
}
func Cpu__m_getCacheSize_0(this int64) int64 {
	return jm_get_1__hU(Cpu__uget_cpuHashMap(this), CpuInfo__sget_CACHESIZE())
	return 0
	return 0
}
func Cpu__m_compareTo_1__pO(this int64, p_cpuInterface int64) int64 {
	var l_cpuInterface int64 = p_cpuInterface
	_ = l_cpuInterface
	return 1
	return 0
	return 0
}
func Cpu__m_compareTo_1__pO(this int64, p_componentInterface int64) int64 {
	var l_componentInterface int64 = p_componentInterface
	_ = l_componentInterface
	return 1
	return 0
	return 0
}
func Cpu__m_toString_0(this int64) int64 {
	var l_commonLabels int64 = CommonLabels__s_getInstance_0()
	_ = l_commonLabels
	if (jexc != 0) {
		return 0
	}
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	var l_stringMaker int64 = StringMaker__new_0()
	_ = l_stringMaker
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_PROCESSOR())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getProcessor_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_VENDORID())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getVendorId_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_CPUFAMILY())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getCpuFamily_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_MODEL())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getModel_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_MODELNAME())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getModelName_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_STEPPING())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getStepping_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_CPUMHZ())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getCpuSpeed_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringMaker, jgetf_NEW_LINE(l_commonSeps))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_toString_0(CpuInfo__sget_CACHESIZE())), jgetf_COLON_SEP(l_commonLabels)), jr_strOf(jm_getCacheSize_0(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringMaker)
	return 0
	return 0
}
var jls_a2b50cea2ab7 int64 = 0
var jls_8d441d468e66 int64 = 0
var jls_e25474ab3adc int64 = 0

