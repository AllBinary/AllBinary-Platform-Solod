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
// jpackage org.allbinary.logic.system.security.licensing.registration
// jclass RegistrationConfiguration extends Object
// jfield RegistrationConfiguration logUtil registrationCode NAME FILE
var RegistrationConfiguration__sinit int64 = 0
var RegistrationConfiguration__sv_SINGLETON int64 = 0
func RegistrationConfiguration__sget_SINGLETON() int64 {
	RegistrationConfiguration__clinit()
	return RegistrationConfiguration__sv_SINGLETON
	return 0
}
func RegistrationConfiguration__sset_SINGLETON(v int64) int64 {
	RegistrationConfiguration__clinit()
	RegistrationConfiguration__sv_SINGLETON = v
	return v
	return 0
}
func RegistrationConfiguration__clinit() int64 {
	if (RegistrationConfiguration__sinit != 0) {
		return 0
	}
	RegistrationConfiguration__sinit = 1
	Object__clinit()
	RegistrationConfiguration__sv_SINGLETON = RegistrationConfiguration__new_0()
	return 0
	return 0
}
func RegistrationConfiguration__initFields(this int64) int64 {
	RegistrationConfiguration__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RegistrationConfiguration__uset_registrationCode(this, jr_literal(&jls_794da4057677, "No Registration Code"))
	if (jexc != 0) {
		return 0
	}
	RegistrationConfiguration__uset_NAME(this, jr_literal(&jls_18ecae322f05, "registrationid"))
	if (jexc != 0) {
		return 0
	}
	RegistrationConfiguration__uset_FILE(this, jr_literal(&jls_26322c8eb435, "Registration.dat"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RegistrationConfiguration__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RegistrationConfiguration__initFields(this)
	for {
		if jt(jm_isFile_1__hS(FileFactory__s_getInstance_0(), RegistrationConfiguration__uget_FILE(this))) {
			jm_read_0(this)
			if (jexc != 0) {
				break
			}
		} else {
			jm_write_0(this)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(RegistrationConfiguration__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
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
func RegistrationConfiguration__new_0() int64 {
	RegistrationConfiguration__clinit()
	var this int64 = jnew(jcid_RegistrationConfiguration, jsize_RegistrationConfiguration)
	_ = this
	RegistrationConfiguration__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RegistrationConfiguration__s_getInstance_0() int64 {
	RegistrationConfiguration__clinit()
	return RegistrationConfiguration__sget_SINGLETON()
	return 0
	return 0
}
func RegistrationConfiguration__m_read_0(this int64) int64 {
	var l_fileInputStreamFactory int64 = FileStreamFactory__s_getInstance_0()
	_ = l_fileInputStreamFactory
	if (jexc != 0) {
		return 0
	}
	var l_fileInputStream int64 = jm_getFileInputStreamInstance_2__hSS(l_fileInputStreamFactory, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), RegistrationConfiguration__uget_FILE(this))
	_ = l_fileInputStream
	if (jexc != 0) {
		return 0
	}
	var l_dataInputStream int64 = DataInputStream__new_1(l_fileInputStream)
	_ = l_dataInputStream
	if (jexc != 0) {
		return 0
	}
	jm_setRegistrationCode_1__hS(this, jm_readUTF_0(l_dataInputStream))
	if (jexc != 0) {
		return 0
	}
	PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_e0f3e5010595, "Read Configuration: ")), jm_toString_0(this))), this, jr_literal(&jls_0b6a56e380f4, "read"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RegistrationConfiguration__m_write_0(this int64) int64 {
	var l_dataOutputStream int64 = 0
	_ = l_dataOutputStream
	for {
		jm_putF_3__hSOS(RegistrationConfiguration__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_fe63503f5189, "Write Configuration: ")), jm_toString_0(this))), this, jr_literal(&jls_7bdea6580762, "write"))
		if (jexc != 0) {
			break
		}
		var l_fileInputStreamFactory int64 = FileStreamFactory__s_getInstance_0()
		_ = l_fileInputStreamFactory
		if (jexc != 0) {
			break
		}
		var l_fileOutputStream int64 = jm_getFileOutputStreamInstance_2__hSS(l_fileInputStreamFactory, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), RegistrationConfiguration__uget_FILE(this))
		_ = l_fileOutputStream
		if (jexc != 0) {
			break
		}
		l_dataOutputStream = AbDataOutputStream__new_1(l_fileOutputStream)
		if (jexc != 0) {
			break
		}
		jm_writeUTF_1__hO(l_dataOutputStream, jm_getRegistrationCode_0(this))
		if (jexc != 0) {
			break
		}
		jm_flush_0(l_dataOutputStream)
		if (jexc != 0) {
			break
		}
		break
	}
	{
		var jsave_N71475 int64 = jexc
		_ = jsave_N71475
		jexc = 0
		jm_close_1__hO(StreamUtil__s_getInstance_0(), l_dataOutputStream)
		if (jexc != 0) {
			return 0
		}
		if (jexc == 0) {
			jexc = jsave_N71475
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RegistrationConfiguration__m_toString_0(this int64) int64 {
	return jm_toString_0(jm_append_1(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_2a9fe107c9a2, "Registration Code: ")), jr_strOf(jm_getRegistrationCode_0(this))))
	return 0
	return 0
}
func RegistrationConfiguration__m_setRegistrationCode_1__pS(this int64, p_registrationCode int64) int64 {
	var l_registrationCode int64 = p_registrationCode
	_ = l_registrationCode
	RegistrationConfiguration__uset_registrationCode(this, l_registrationCode)
	return 0
	return 0
}
func RegistrationConfiguration__m_getRegistrationCode_0(this int64) int64 {
	return RegistrationConfiguration__uget_registrationCode(this)
	return 0
	return 0
}
var jls_794da4057677 int64 = 0
var jls_18ecae322f05 int64 = 0
var jls_26322c8eb435 int64 = 0
var jls_e0f3e5010595 int64 = 0
var jls_0b6a56e380f4 int64 = 0
var jls_fe63503f5189 int64 = 0
var jls_7bdea6580762 int64 = 0
var jls_2a9fe107c9a2 int64 = 0

