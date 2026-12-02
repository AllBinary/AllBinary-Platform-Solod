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
// jpackage org.allbinary.business.init
// jclass InstallerInfo extends Object
// jfield InstallerInfo logUtil
var InstallerInfo__sinit int64 = 0
var InstallerInfo__sv_instance int64 = 0
func InstallerInfo__sget_instance() int64 {
	InstallerInfo__clinit()
	return InstallerInfo__sv_instance
	return 0
}
func InstallerInfo__sset_instance(v int64) int64 {
	InstallerInfo__clinit()
	InstallerInfo__sv_instance = v
	return v
	return 0
}
var InstallerInfo__sv_INITFILENAME int64 = 0
func InstallerInfo__sget_INITFILENAME() int64 {
	InstallerInfo__clinit()
	return InstallerInfo__sv_INITFILENAME
	return 0
}
func InstallerInfo__sset_INITFILENAME(v int64) int64 {
	InstallerInfo__clinit()
	InstallerInfo__sv_INITFILENAME = v
	return v
	return 0
}
var InstallerInfo__sv_PACKAGE int64 = 0
func InstallerInfo__sget_PACKAGE() int64 {
	InstallerInfo__clinit()
	return InstallerInfo__sv_PACKAGE
	return 0
}
func InstallerInfo__sset_PACKAGE(v int64) int64 {
	InstallerInfo__clinit()
	InstallerInfo__sv_PACKAGE = v
	return v
	return 0
}
var InstallerInfo__sv_userName int64 = 0
func InstallerInfo__sget_userName() int64 {
	InstallerInfo__clinit()
	return InstallerInfo__sv_userName
	return 0
}
func InstallerInfo__sset_userName(v int64) int64 {
	InstallerInfo__clinit()
	InstallerInfo__sv_userName = v
	return v
	return 0
}
var InstallerInfo__sv_password int64 = 0
func InstallerInfo__sget_password() int64 {
	InstallerInfo__clinit()
	return InstallerInfo__sv_password
	return 0
}
func InstallerInfo__sset_password(v int64) int64 {
	InstallerInfo__clinit()
	InstallerInfo__sv_password = v
	return v
	return 0
}
var InstallerInfo__sv_hasRead int64 = 0
func InstallerInfo__sget_hasRead() int64 {
	InstallerInfo__clinit()
	return InstallerInfo__sv_hasRead
	return 0
}
func InstallerInfo__sset_hasRead(v int64) int64 {
	InstallerInfo__clinit()
	InstallerInfo__sv_hasRead = v
	return v
	return 0
}
func InstallerInfo__clinit() int64 {
	if (InstallerInfo__sinit != 0) {
		return 0
	}
	InstallerInfo__sinit = 1
	Object__clinit()
	InstallerInfo__sv_instance = InstallerInfo__new_0()
	InstallerInfo__sv_INITFILENAME = jr_literal(&jls_223ca8b532f0, "installerdata.dat")
	InstallerInfo__sv_PACKAGE = jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())
	InstallerInfo__sv_userName = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	InstallerInfo__sv_password = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	InstallerInfo__sv_hasRead = 0
	return 0
	return 0
}
func InstallerInfo__initFields(this int64) int64 {
	InstallerInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InstallerInfo__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InstallerInfo__initFields(this)
	return 0
	return 0
}
func InstallerInfo__new_0() int64 {
	InstallerInfo__clinit()
	var this int64 = jnew(jcid_InstallerInfo, jsize_InstallerInfo)
	_ = this
	InstallerInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InstallerInfo__m_write_0(this int64) int64 {
	var l_FILEABPATH int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getMainPath_0(), InstallerInfo__sget_PACKAGE()), InstallerInfo__sget_INITFILENAME())
	_ = l_FILEABPATH
	if (jexc != 0) {
		return 0
	}
	for {
		var l_newFile int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_FILEABPATH)
		_ = l_newFile
		if (jexc != 0) {
			break
		}
		jm_createNewFile_0(l_newFile)
		if (jexc != 0) {
			break
		}
		var l_dataOutputStream int64 = jm_getInstanceForAbFile_1__hO(DataOutputStreamFactory__s_getInstance_0(), l_newFile)
		_ = l_dataOutputStream
		if (jexc != 0) {
			break
		}
		var l_cryptedUserName int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(1), jm_getUserName_0(this)))
		_ = l_cryptedUserName
		if (jexc != 0) {
			break
		}
		var l_cryptedPassword int64 = jm_getBytes_0(jm_encrypt_1__hO(WeakCrypt__new_1(2), jm_getPassword_0(this)))
		_ = l_cryptedPassword
		if (jexc != 0) {
			break
		}
		jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedUserName))
		if (jexc != 0) {
			break
		}
		jm_writeUTF_1__hS(l_dataOutputStream, DatabaseEncoder__s_encode_1__hA(l_cryptedPassword))
		if (jexc != 0) {
			break
		}
		InstallerInfo__sset_hasRead(0)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InstallerInfo__uget_logUtil(this), jr_literal(&jls_7cbd524d3e2f, "Failed"), this, jr_literal(&jls_7bdea6580762, "write"))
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
func InstallerInfo__m_read_0(this int64) int64 {
	var l_FILEABPATH int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getMainPath_0(), InstallerInfo__sget_PACKAGE()), InstallerInfo__sget_INITFILENAME())
	_ = l_FILEABPATH
	if (jexc != 0) {
		return 0
	}
	for {
		var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_FILEABPATH)
		_ = l_file
		if (jexc != 0) {
			break
		}
		if jt(jm_isFile_0(l_file)) {
			var l_iFile int64 = AbFileLocalInputStream__new_1(l_file)
			_ = l_iFile
			if (jexc != 0) {
				break
			}
			var l_iData int64 = AbDataInputStream__new_1(l_iFile)
			_ = l_iData
			if (jexc != 0) {
				break
			}
			var l_decryptedUserName int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
			_ = l_decryptedUserName
			if (jexc != 0) {
				break
			}
			var l_decryptedPassword int64 = jr_newString1(DatabaseEncoder__s_decode_1__hS(jm_readUTF_0(l_iData)))
			_ = l_decryptedPassword
			if (jexc != 0) {
				break
			}
			jm_setUserName_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(1), l_decryptedUserName))
			if (jexc != 0) {
				break
			}
			jm_setPassword_1__hU(this, jm_decrypt_1__hS(WeakCrypt__new_1(2), l_decryptedPassword))
			if (jexc != 0) {
				break
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(InstallerInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_215998d2b007, "Not a File - Failed Loading: "), jm_toString_0(l_FILEABPATH)), this, jr_literal(&jls_0b6a56e380f4, "read"))
				if (jexc != 0) {
					break
				}
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InstallerInfo__uget_logUtil(this), jr_literal(&jls_7cbd524d3e2f, "Failed"), this, jr_literal(&jls_0b6a56e380f4, "read"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InstallerInfo__s_setHasRead_1__pZ(p_value int64) int64 {
	InstallerInfo__clinit()
	var l_value int64 = p_value
	_ = l_value
	InstallerInfo__sset_hasRead(l_value)
	return 0
	return 0
}
func InstallerInfo__m_setUserName_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	InstallerInfo__sset_userName(l_userName)
	return 0
	return 0
}
func InstallerInfo__m_setPassword_1__pS(this int64, p_password int64) int64 {
	var l_password int64 = p_password
	_ = l_password
	InstallerInfo__sset_password(l_password)
	return 0
	return 0
}
func InstallerInfo__m_updateIfNeeded_0(this int64) int64 {
	if jt(jnot(InstallerInfo__sget_hasRead())) {
		InstallerInfo__sset_hasRead(1)
		jm_read_0(this)
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jb((InstallerInfo__sget_userName() == 0))) || jt(jb((InstallerInfo__sget_password() == 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(InstallerInfo__uget_logUtil(this), jr_literal(&jls_7cbd524d3e2f, "Failed"), this, jr_literal(&jls_1e1d6e5f7814, "updateIfNeeded"))
				if (jexc != 0) {
					return 0
				}
			}
		}
	}
	return 0
	return 0
}
func InstallerInfo__m_getUserName_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return InstallerInfo__sget_userName()
	return 0
	return 0
}
func InstallerInfo__m_getPassword_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return InstallerInfo__sget_password()
	return 0
	return 0
}
func InstallerInfo__m_isValid_2__pSS(this int64, p_userName int64, p_password int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_password int64 = p_password
	_ = l_password
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((jt(jb((jt(jb((InstallerInfo__uget_userName(this) != 0))) && jt(jb((jm_compareTo_1__hS(InstallerInfo__uget_userName(this), l_userName) == 0)))))) && jt(jb((InstallerInfo__uget_password(this) != 0)))))) && jt(jb((jm_compareTo_1__hS(InstallerInfo__uget_password(this), l_password) == 0)))))) {
		return 1
	}
	return 0
	return 0
	return 0
}
var jls_223ca8b532f0 int64 = 0
var jls_7cbd524d3e2f int64 = 0
var jls_7bdea6580762 int64 = 0
var jls_215998d2b007 int64 = 0
var jls_0b6a56e380f4 int64 = 0
var jls_1e1d6e5f7814 int64 = 0

