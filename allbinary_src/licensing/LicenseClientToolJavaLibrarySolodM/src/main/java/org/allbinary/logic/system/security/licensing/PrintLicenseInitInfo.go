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
// jclass PrintLicenseInitInfo extends Object
var PrintLicenseInitInfo__sinit int64 = 0
var PrintLicenseInitInfo__sv_PATH int64 = 0
func PrintLicenseInitInfo__sget_PATH() int64 {
	PrintLicenseInitInfo__clinit()
	return PrintLicenseInitInfo__sv_PATH
	return 0
}
func PrintLicenseInitInfo__sset_PATH(v int64) int64 {
	PrintLicenseInitInfo__clinit()
	PrintLicenseInitInfo__sv_PATH = v
	return v
	return 0
}
func PrintLicenseInitInfo__clinit() int64 {
	if (PrintLicenseInitInfo__sinit != 0) {
		return 0
	}
	PrintLicenseInitInfo__sinit = 1
	Object__clinit()
	PrintLicenseInitInfo__sv_PATH = jr_literal(&jls_e460fff4c85e, "G:\\mnt\\bc\\mydev\\work\\allbinary_src\\licensing\\data\\")
	return 0
	return 0
}
func PrintLicenseInitInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func PrintLicenseInitInfo__init_1(this int64, p_options int64) int64 {
	var l_options int64 = p_options
	_ = l_options
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PrintLicenseInitInfo__initFields(this)
	jm_setFilePath_1__hS(LicenseInitInfoUtil__s_getInstance_0(), jr_concat(PrintLicenseInitInfo__sget_PATH(), jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PrintLicenseInitInfo__new_1(p_options int64) int64 {
	PrintLicenseInitInfo__clinit()
	var this int64 = jnew(jcid_PrintLicenseInitInfo, jsize_PrintLicenseInitInfo)
	_ = this
	PrintLicenseInitInfo__init_1(this, p_options)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PrintLicenseInitInfo__m_getLicenseInitInfo_0(this int64) int64 {
	var l_licenseInitInfoUtil int64 = LicenseInitInfoUtil__s_getInstance_0()
	_ = l_licenseInitInfoUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isFile_1__hS(FileFactory__s_getInstance_0(), jm_getFilePath_0(l_licenseInitInfoUtil))) {
		return jm_read_0(l_licenseInitInfoUtil)
	} else {
		jr_println(jr_concat(jr_literal(&jls_17a57611ac35, "No Licence File at: "), jm_getFilePath_0(l_licenseInitInfoUtil)))
		if (jexc != 0) {
			return 0
		}
		return LicenseInitInfo__new_0()
	}
	return 0
	return 0
}
func PrintLicenseInitInfo__m_printInitInfo_0(this int64) int64 {
	for {
		var l_licenseInitInfo int64 = jm_getLicenseInitInfo_0(this)
		_ = l_licenseInitInfo
		if (jexc != 0) {
			break
		}
		jr_println(jr_concat(jr_literal(&jls_d1d26d8a1afd, "License ID: "), jm_getLicenseId_0(l_licenseInitInfo)))
		if (jexc != 0) {
			break
		}
		var l_list int64 = jm_getServerList_0(l_licenseInitInfo)
		_ = l_list
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_list)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N68511 bool = true
			_ = jfirst_N68511
			for {
				if (!jfirst_N68511) {
					l_index = ji((l_index + 1))
				}
				jfirst_N68511 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				jr_println(jr_concat(jr_literal(&jls_01e55e9f4fdf, "Lic Serv: "), jr_strOf(jm_get_1__hI(l_list, l_index))))
				if (jexc != 0) {
					break
				}
			}
		}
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
func PrintLicenseInitInfo__s_main_1__pA(p_args int64) int64 {
	PrintLicenseInitInfo__clinit()
	var l_args int64 = p_args
	_ = l_args
	var l_initInfo int64 = PrintLicenseInitInfo__new_1(l_args)
	_ = l_initInfo
	if (jexc != 0) {
		return 0
	}
	jm_printInitInfo_0(l_initInfo)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e460fff4c85e int64 = 0
var jls_17a57611ac35 int64 = 0
var jls_d1d26d8a1afd int64 = 0
var jls_01e55e9f4fdf int64 = 0
var jls_b1867a11ff92 int64 = 0

