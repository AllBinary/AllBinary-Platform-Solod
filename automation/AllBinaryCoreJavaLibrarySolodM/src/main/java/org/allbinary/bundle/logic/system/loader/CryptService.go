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
// jpackage org.allbinary.bundle.logic.system.loader
// jclass CryptService extends Object
// jfield CryptService logUtil commonStrings abCryptUtil
var CryptService__sinit int64 = 0
func CryptService__clinit() int64 {
	if (CryptService__sinit != 0) {
		return 0
	}
	CryptService__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CryptService__initFields(this int64) int64 {
	CryptService__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CryptService__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CryptService__uset_abCryptUtil(this, AbCryptUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CryptService__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CryptService__initFields(this)
	jm_init_2__hUS(Globals__s_getInstance_0(), jm_getClassLoader_0(jr_classNameOf(this)), jr_literal(&jls_35b69e97519e, "./"))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(CryptService__uget_logUtil(this), jr_concat(jr_literal(&jls_eb31ce1958d7, "Set Globals: "), URLGLOBALS__s_getWebappPath_0()), this, jgetf_CONSTRUCTOR(CryptService__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CryptService__new_0() int64 {
	CryptService__clinit()
	var this int64 = jnew(jcid_CryptService, jsize_CryptService)
	_ = this
	CryptService__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CryptService__m_getDecryptedInputStream_3__pOSO(this int64, p_abeClientInformation int64, p_name int64, p_inputStream int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_name int64 = p_name
	_ = l_name
	var l_inputStream int64 = p_inputStream
	_ = l_inputStream
	for {
		var l_key int64 = jm_getKey_2__hOS(AbKeys__s_getInstance_0(), l_abeClientInformation, l_name)
		_ = l_key
		if (jexc != 0) {
			break
		}
		var l_decrypted int64 = jm_decrypt_2__hOS(CryptService__uget_abCryptUtil(this), l_inputStream, l_key)
		_ = l_decrypted
		if (jexc != 0) {
			break
		}
		return ByteArrayInputStream__new_1(l_decrypted)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_showLicenseDialog_2__hOU(this, l_abeClientInformation, l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_showLicenseDialog_2__hOU(this, l_abeClientInformation, l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func CryptService__m_showLicenseDialog_2__pOO(this int64, p_abeClientInformation int64, p_e int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_e int64 = p_e
	_ = l_e
	for {
		jm_put_4__hSOSO(CryptService__uget_logUtil(this), jgetf_EXCEPTION(CryptService__uget_commonStrings(this)), this, jgetf_INIT(CryptService__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			break
		}
		var l_basicTextJDialog int64 = BasicTextJDialog__new_1(jm_getMessage_0(l_e))
		_ = l_basicTextJDialog
		if (jexc != 0) {
			break
		}
		for {
			var l_abeLicenseInterface int64 = jm_getLicenseInstance_1__hO(AbeLicenseInterfaceFactory__s_getInstance_0(), l_abeClientInformation)
			_ = l_abeLicenseInterface
			if (jexc != 0) {
				break
			}
			if jt(jb((l_abeLicenseInterface != AbeNoLicense__s_getInstance_0()))) {
				if jt(jm_isValid_0(l_abeLicenseInterface)) {
					jm_setText_1__hS(l_basicTextJDialog, jr_literal(&jls_d5322800ab38, "Subscription Invalid"))
					if (jexc != 0) {
						break
					}
				}
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
			var l_e2 int64 = jexc
			_ = l_e2
			jexc = 0
			jm_put_4__hSOSU(CryptService__uget_logUtil(this), jgetf_EXCEPTION(CryptService__uget_commonStrings(this)), this, jgetf_INIT(CryptService__uget_commonStrings(this)), l_e2)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		jm_addCloseListener_1__hO(l_basicTextJDialog, ExitCloseListener__new_0())
		if (jexc != 0) {
			break
		}
		jm_setVisible_1__hZ(l_basicTextJDialog, 1)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e3 int64 = jexc
		_ = l_e3
		jexc = 0
		jm_put_4__hSOSU(CryptService__uget_logUtil(this), jgetf_EXCEPTION(CryptService__uget_commonStrings(this)), this, jgetf_INIT(CryptService__uget_commonStrings(this)), l_e3)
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
var jls_35b69e97519e int64 = 0
var jls_eb31ce1958d7 int64 = 0
var jls_d5322800ab38 int64 = 0

