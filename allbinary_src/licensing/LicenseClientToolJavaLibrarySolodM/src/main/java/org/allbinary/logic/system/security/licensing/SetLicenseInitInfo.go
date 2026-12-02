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
// jpackage org.allbinary.logic.system.security.licensing
// jclass SetLicenseInitInfo extends Object
// jfield SetLicenseInitInfo vector
var SetLicenseInitInfo__sinit int64 = 0
var SetLicenseInitInfo__sv_stdinput int64 = 0
func SetLicenseInitInfo__sget_stdinput() int64 {
	SetLicenseInitInfo__clinit()
	return SetLicenseInitInfo__sv_stdinput
	return 0
}
func SetLicenseInitInfo__sset_stdinput(v int64) int64 {
	SetLicenseInitInfo__clinit()
	SetLicenseInitInfo__sv_stdinput = v
	return v
	return 0
}
func SetLicenseInitInfo__clinit() int64 {
	if (SetLicenseInitInfo__sinit != 0) {
		return 0
	}
	SetLicenseInitInfo__sinit = 1
	Object__clinit()
	SetLicenseInitInfo__sv_stdinput = BufferedReader__new_1(InputStreamReader__new_1(System__sget_in()))
	return 0
	return 0
}
func SetLicenseInitInfo__initFields(this int64) int64 {
	SetLicenseInitInfo__uset_vector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SetLicenseInitInfo__init_1(this int64, p_options int64) int64 {
	var l_options int64 = p_options
	_ = l_options
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SetLicenseInitInfo__initFields(this)
	jm_setFilePath_1__hS(LicenseInitInfoUtil__s_getInstance_0(), jr_concat(PrintLicenseInitInfo__sget_PATH(), jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N68804 bool = true
		_ = jfirst_N68804
		for {
			if (!jfirst_N68804) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68804 = false
			if (!jt(jb((l_index < jr_alen(l_options))))) {
				break
			}
			jm_add_1__hS(SetLicenseInitInfo__uget_vector(this), jr_aget(l_options, l_index))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SetLicenseInitInfo__new_1(p_options int64) int64 {
	SetLicenseInitInfo__clinit()
	var this int64 = jnew(jcid_SetLicenseInitInfo, jsize_SetLicenseInitInfo)
	_ = this
	SetLicenseInitInfo__init_1(this, p_options)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SetLicenseInitInfo__m_getLicenseInitInfo_0(this int64) int64 {
	var l_licenseInitInfoUtil int64 = LicenseInitInfoUtil__s_getInstance_0()
	_ = l_licenseInitInfoUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isFile_1__hS(FileFactory__s_getInstance_0(), jgetf_INITFILENAME(l_licenseInitInfoUtil))) {
		return jm_read_0(l_licenseInitInfoUtil)
	} else {
		return LicenseInitInfo__new_0()
	}
	return 0
	return 0
}
func SetLicenseInitInfo__m_createNewLicenseInitInfo_1__pO(this int64, p_licenceServerVector int64) int64 {
	var l_licenceServerVector int64 = p_licenceServerVector
	_ = l_licenceServerVector
	for {
		if jt(jb((l_licenceServerVector == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_53d9406bf477, "null BasicArrayList Passed - Just Make Empty if you want")))
			if (jexc != 0) {
				break
			}
		}
		var l_licenseInitInfo int64 = jm_getLicenseInitInfo_0(this)
		_ = l_licenseInitInfo
		if (jexc != 0) {
			break
		}
		jr_println(jr_literal(&jls_34261b10195d, "License Serv Example: http://www.dartstatistics.com/LicServ/serverssl.php"))
		if (jexc != 0) {
			break
		}
		jm_clearServers_0(l_licenseInitInfo)
		if (jexc != 0) {
			break
		}
		var l_file int64 = File__new_1(jr_concat(PrintLicenseInitInfo__sget_PATH(), jr_literal(&jls_e711f2bed4fb, "licenseservers.txt")))
		_ = l_file
		if (jexc != 0) {
			break
		}
		var l_reader int64 = FileReader__new_1(l_file)
		_ = l_reader
		if (jexc != 0) {
			break
		}
		var l_lineNumberReader int64 = LineNumberReader__new_1(l_reader)
		_ = l_lineNumberReader
		if (jexc != 0) {
			break
		}
		for jt(jm_ready_0(l_lineNumberReader)) {
			jm_addServer_1__hU(l_licenseInitInfo, jm_readLine_0(l_lineNumberReader))
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		jm_write_1__hO(LicenseInitInfoUtil__s_getInstance_0(), l_licenseInitInfo)
		if (jexc != 0) {
			break
		}
		jm_read_0(LicenseInitInfoUtil__s_getInstance_0())
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jr_print(jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), jr_strOf(l_e)))
		if (jexc != 0) {
			return 0
		}
		jm_printStackTrace_0(l_e)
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
func SetLicenseInitInfo__s_main_1__pA(p_args int64) int64 {
	SetLicenseInitInfo__clinit()
	var l_args int64 = p_args
	_ = l_args
	var l_initInfo int64 = SetLicenseInitInfo__new_1(l_args)
	_ = l_initInfo
	if (jexc != 0) {
		return 0
	}
	jm_createNewLicenseInitInfo_1__hO(l_initInfo, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_53d9406bf477 int64 = 0
var jls_34261b10195d int64 = 0
var jls_e711f2bed4fb int64 = 0
var jls_b1867a11ff92 int64 = 0

