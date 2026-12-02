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
// jpackage org.allbinary.logic.communication.log
// jclass LogUtil extends Object
// jfield LogUtil MESSAGE isFirstException timeDelayHelper abeClientInformation stringBuffer
var LogUtil__sinit int64 = 0
var LogUtil__sv_instance int64 = 0
func LogUtil__sget_instance() int64 {
	LogUtil__clinit()
	return LogUtil__sv_instance
	return 0
}
func LogUtil__sset_instance(v int64) int64 {
	LogUtil__clinit()
	LogUtil__sv_instance = v
	return v
	return 0
}
func LogUtil__clinit() int64 {
	if (LogUtil__sinit != 0) {
		return 0
	}
	LogUtil__sinit = 1
	Object__clinit()
	LogUtil__sv_instance = LogUtil__new_0()
	return 0
	return 0
}
func LogUtil__initFields(this int64) int64 {
	LogUtil__uset_MESSAGE(this, jr_literal(&jls_9040ca9bfe0a, "message"))
	if (jexc != 0) {
		return 0
	}
	LogUtil__uset_isFirstException(this, 1)
	if (jexc != 0) {
		return 0
	}
	LogUtil__uset_timeDelayHelper(this, TimeDelayHelper__new_1(200000))
	if (jexc != 0) {
		return 0
	}
	LogUtil__uset_stringBuffer(this, StringMaker__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__s_getInstance_0() int64 {
	LogUtil__clinit()
	return LogUtil__sget_instance()
	return 0
	return 0
}
func LogUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogUtil__initFields(this)
	return 0
	return 0
}
func LogUtil__new_0() int64 {
	LogUtil__clinit()
	var this int64 = jnew(jcid_LogUtil, jsize_LogUtil)
	_ = this
	LogUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogUtil__m_putL_1__pO(this int64, p_log int64) int64 {
	var l_log int64 = p_log
	_ = l_log
	if jt(jb((l_log == 0))) {
		return 0
	}
	var l_specialMessage int64 = jm_getSpecialMessage_0(l_log)
	_ = l_specialMessage
	if (jexc != 0) {
		return 0
	}
	var l_anyType int64 = jm_getObject_0(l_log)
	_ = l_anyType
	if (jexc != 0) {
		return 0
	}
	var l_functionName int64 = jm_getFunctionName_0(l_log)
	_ = l_functionName
	if (jexc != 0) {
		return 0
	}
	var l_exception int64 = jm_getThrowable_0(l_log)
	_ = l_exception
	if (jexc != 0) {
		return 0
	}
	jm_put_4__hSOSO(this, l_specialMessage, l_anyType, l_functionName, l_exception)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUtil__m_putF_3__pSOS(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	return 0
	return 0
}
func LogUtil__m_putFS_3__pSSS(this int64, p_specialMessage int64, p_className int64, p_functionName int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	return 0
	return 0
}
func LogUtil__m_put_4__pSOSO(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	if jt(jb((l_exception != 0))) {
		if jt(jb((jm_compareTo_1__hS(jr_classNameOf(l_exception), jm_getName_0(jr_literal(&jls_d8c5a8757038, "XmlRpcException"))) == 0))) {
			return 0
		}
		if jt(jb((jm_compareTo_1__hS(jr_classNameOf(l_exception), jm_getName_0(jr_literal(&jls_3f85b677dc50, "IOException"))) == 0))) {
			return 0
		}
		if jt(jb((jt(LogUtil__uget_isFirstException(this)) || jt(jm_isTimeTNT_0(LogUtil__uget_timeDelayHelper(this)))))) {
			var l_className int64 = jgetf_EMPTY(CommonStrings__s_getInstance_0())
			_ = l_className
			if (jexc != 0) {
				return 0
			}
			LogUtil__uset_isFirstException(this, 0)
			if jt(jb((jt(jb((l_anyType != 0))) && jt(jb((jr_classNameOf(l_anyType) != 0)))))) {
				l_className = jr_newString1(jr_classNameOf(l_anyType))
				if (jexc != 0) {
					return 0
				}
			}
			var l_message int64 = jm_get_4__hSSSO(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage, l_exception)
			_ = l_message
			if (jexc != 0) {
				return 0
			}
			for {
				jr_println(jr_literal(&jls_de3b8a31a395, "Eeeek"))
				if (jexc != 0) {
					break
				}
				if jt(jb((LogUtil__uget_abeClientInformation(this) == 0))) {
					jthrow(RuntimeException__new_0())
					if (jexc != 0) {
						break
					}
				}
				var l_hashtable int64 = jm_toHashtable_0(LogUtil__uget_abeClientInformation(this))
				_ = l_hashtable
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(LogUtil__uget_stringBuffer(this), 0, jm_length_0(LogUtil__uget_stringBuffer(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(LogUtil__uget_stringBuffer(this), l_message)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(LogUtil__uget_stringBuffer(this), jgetf_SPACE(CommonSeps__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(LogUtil__uget_stringBuffer(this), jm_get_0(SpecialMessageUtil__s_getInstance_0()))
				if (jexc != 0) {
					break
				}
				jm_put_2__hSS(l_hashtable, LogUtil__uget_MESSAGE(this), jm_toString_0(LogUtil__uget_stringBuffer(this)))
				if (jexc != 0) {
					break
				}
				jm_get_1__hO(XmlRpcRemoteLogClient__new_1(LogUtil__uget_abeClientInformation(this)), l_hashtable)
				if (jexc != 0) {
					break
				}
				break
			}
			if ((jexc != 0) && (jr_catch(jcid_Throwable))) {
				var l_e int64 = jexc
				_ = l_e
				jexc = 0
				jr_println(jr_literal(&jls_970ebae7d2a4, "Exception"))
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
		}
	}
	return 0
	return 0
}
var jls_9040ca9bfe0a int64 = 0
var jls_d8c5a8757038 int64 = 0
var jls_3f85b677dc50 int64 = 0
var jls_de3b8a31a395 int64 = 0
var jls_970ebae7d2a4 int64 = 0

