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
// jpackage org.allbinary.logic.system.hardware.android
// jclass AndroidHardware extends Object implements HardwareInterface
// jfield AndroidHardware logUtil commonStrings componentInterfaceVector PROC_BUS_INPUT_DIRECTORY DEVICES MINHARDWARE
var AndroidHardware__sinit int64 = 0
func AndroidHardware__clinit() int64 {
	if (AndroidHardware__sinit != 0) {
		return 0
	}
	AndroidHardware__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AndroidHardware__initFields(this int64) int64 {
	AndroidHardware__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidHardware__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AndroidHardware__uset_componentInterfaceVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	AndroidHardware__uset_PROC_BUS_INPUT_DIRECTORY(this, jr_literal(&jls_a33fd92d25d0, "/proc/bus/input/"))
	if (jexc != 0) {
		return 0
	}
	AndroidHardware__uset_DEVICES(this, jr_concat(AndroidHardware__uget_PROC_BUS_INPUT_DIRECTORY(this), jr_literal(&jls_2fc525d1c799, "devices/")))
	if (jexc != 0) {
		return 0
	}
	AndroidHardware__uset_MINHARDWARE(this, 3)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidHardware__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidHardware__initFields(this)
	jm_init_1__hS(this, AndroidHardware__uget_DEVICES(this))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(AndroidHardware__uget_componentInterfaceVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_size < AndroidHardware__uget_MINHARDWARE(this)))) {
		jthrow(Exception__new_1(jr_literal(&jls_1b4dabdf8574, "Not Enough Data For A Valid License On Linux")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AndroidHardware__new_0() int64 {
	AndroidHardware__clinit()
	var this int64 = jnew(jcid_AndroidHardware, jsize_AndroidHardware)
	_ = this
	AndroidHardware__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidHardware__m_init_1__pS(this int64, p_filePath int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	var l_lineNumberReader int64 = NullCloseable__sget_NULL_CLOSEABLE()
	_ = l_lineNumberReader
	for {
		l_lineNumberReader = jm_get_1__hS(this, l_filePath)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AndroidHardware__uget_logUtil(this), jr_concat(jr_literal(&jls_35214612508e, "Hardware Data: "), jm_toString_0(this)), this, jgetf_INIT(AndroidHardware__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	{
		var jsave_N69939 int64 = jexc
		_ = jsave_N69939
		jexc = 0
		if jt(jb((l_lineNumberReader != 0))) {
			jm_close_0(l_lineNumberReader)
			if (jexc != 0) {
				return 0
			}
		}
		if (jexc == 0) {
			jexc = jsave_N69939
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidHardware__m_get_1__pS(this int64, p_filePath int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	AndroidHardware__uset_componentInterfaceVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_pciFile int64 = FileReader__new_1(l_filePath)
	_ = l_pciFile
	if (jexc != 0) {
		return 0
	}
	var l_lineNumberReader int64 = LineNumberReader__new_1(l_pciFile)
	_ = l_lineNumberReader
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(AndroidHardware__uget_logUtil(this), jr_literal(&jls_4d3863953bd1, "File Found"), this, jgetf_CONSTRUCTOR(AndroidHardware__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_nextLine int64 = jm_readLine_0(l_lineNumberReader)
	_ = l_nextLine
	if (jexc != 0) {
		return 0
	}
	for jt(jb((l_nextLine != 0))) {
		l_nextLine = jm_readLine_0(l_lineNumberReader)
		if (jexc != 0) {
			break
		}
		jm_add_1__hO(AndroidHardware__uget_componentInterfaceVector(this), UnknownHardware__new_1(l_nextLine))
		if (jexc != 0) {
			break
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_lineNumberReader
	return 0
	return 0
}
func AndroidHardware__m_getComponent_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(AndroidHardware__uget_componentInterfaceVector(this), l_index)
	return 0
	return 0
}
func AndroidHardware__m_toString_0(this int64) int64 {
	var l_stringBuilder int64 = StringMaker__new_0()
	_ = l_stringBuilder
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(AndroidHardware__uget_componentInterfaceVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70873 bool = true
		_ = jfirst_N70873
		for {
			if (!jfirst_N70873) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70873 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_componentInterface int64 = jm_get_1__hI(AndroidHardware__uget_componentInterfaceVector(this), l_index)
			_ = l_componentInterface
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuilder, jm_toString_0(l_componentInterface))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuilder, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuilder)
	return 0
	return 0
}
func AndroidHardware__m_compareTo_1__pO(this int64, p_hardwareInterface int64) int64 {
	var l_hardwareInterface int64 = p_hardwareInterface
	_ = l_hardwareInterface
	return 1
	return 0
	return 0
}
func AndroidHardware__m_difference_1__pO(this int64, p_hardwareInterface int64) int64 {
	var l_hardwareInterface int64 = p_hardwareInterface
	_ = l_hardwareInterface
	return jgetf_NULL_TABLE(StdUtil__s_getInstance_0())
	return 0
	return 0
}
var jls_a33fd92d25d0 int64 = 0
var jls_2fc525d1c799 int64 = 0
var jls_1b4dabdf8574 int64 = 0
var jls_35214612508e int64 = 0
var jls_4d3863953bd1 int64 = 0

