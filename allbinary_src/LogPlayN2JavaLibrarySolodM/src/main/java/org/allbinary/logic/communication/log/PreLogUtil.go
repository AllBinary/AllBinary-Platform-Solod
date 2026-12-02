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
// jclass PreLogUtil extends Object
// jabstract PreLogUtil getClassName_1
var PreLogUtil__sinit int64 = 0
var PreLogUtil__sv_LOG_SUCCESS int64 = 0
func PreLogUtil__sget_LOG_SUCCESS() int64 {
	PreLogUtil__clinit()
	return PreLogUtil__sv_LOG_SUCCESS
	return 0
}
func PreLogUtil__sset_LOG_SUCCESS(v int64) int64 {
	PreLogUtil__clinit()
	PreLogUtil__sv_LOG_SUCCESS = v
	return v
	return 0
}
func PreLogUtil__clinit() int64 {
	if (PreLogUtil__sinit != 0) {
		return 0
	}
	PreLogUtil__sinit = 1
	Object__clinit()
	PreLogUtil__sv_LOG_SUCCESS = jr_literal(&jls_24f278e907fa, "org.allbinary: ")
	return 0
	return 0
}
func PreLogUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func PreLogUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PreLogUtil__initFields(this)
	return 0
	return 0
}
func PreLogUtil__new_0() int64 {
	PreLogUtil__clinit()
	var this int64 = jnew(jcid_PreLogUtil, jsize_PreLogUtil)
	_ = this
	PreLogUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PreLogUtil__s_put_3__pSOS(p_specialMessage int64, p_anyType int64, p_functionName int64) int64 {
	PreLogUtil__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_className int64 = PreLogUtil__s_getClassName_1__hO(l_anyType)
	_ = l_className
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_className == 0))) {
		l_className = jgetf_EMPTY(CommonStrings__s_getInstance_0())
		if (jexc != 0) {
			return 0
		}
	}
	l_className = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_className), jgetf_FORWARD_SLASH(CommonSeps__s_getInstance_0())), jm_toString_1__hO(StringUtil__s_getInstance_0(), l_anyType)))
	if (jexc != 0) {
		return 0
	}
	var l_message int64 = jm_getS_3__hSSS(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage)
	_ = l_message
	if (jexc != 0) {
		return 0
	}
	jm_debug_1__hS(jm_log_0(PlayN__s_getInstance_0()), jr_concat(PreLogUtil__sget_LOG_SUCCESS(), l_message))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PreLogUtil__s_putOE_4__pSOSO(p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
	PreLogUtil__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	var l_className int64 = PreLogUtil__s_getClassName_1__hO(l_anyType)
	_ = l_className
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_className == 0))) {
		l_className = jgetf_EMPTY(CommonStrings__s_getInstance_0())
		if (jexc != 0) {
			return 0
		}
	}
	l_className = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_className), jgetf_FORWARD_SLASH(CommonSeps__s_getInstance_0())), jm_toString_1__hO(StringUtil__s_getInstance_0(), l_anyType)))
	if (jexc != 0) {
		return 0
	}
	var l_message int64 = jm_get_4__hSSSO(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage, l_exception)
	_ = l_message
	if (jexc != 0) {
		return 0
	}
	jm_error_2__hSO(jm_log_0(PlayN__s_getInstance_0()), jr_concat(PreLogUtil__sget_LOG_SUCCESS(), l_message), l_exception)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PreLogUtil__s_putS_3__pSSS(p_specialMessage int64, p_className int64, p_functionName int64) int64 {
	PreLogUtil__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_message int64 = jm_getS_3__hSSS(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage)
	_ = l_message
	if (jexc != 0) {
		return 0
	}
	jm_debug_1__hS(jm_log_0(PlayN__s_getInstance_0()), jr_concat(PreLogUtil__sget_LOG_SUCCESS(), l_message))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PreLogUtil__s_putSE_4__pSSSO(p_specialMessage int64, p_className int64, p_functionName int64, p_exception int64) int64 {
	PreLogUtil__clinit()
	var l_specialMessage int64 = p_specialMessage
	_ = l_specialMessage
	var l_className int64 = p_className
	_ = l_className
	var l_functionName int64 = p_functionName
	_ = l_functionName
	var l_exception int64 = p_exception
	_ = l_exception
	var l_message int64 = jm_get_4__hSSSO(LogFormatUtil__s_getInstance_0(), l_className, l_functionName, l_specialMessage, l_exception)
	_ = l_message
	if (jexc != 0) {
		return 0
	}
	jm_error_2__hSO(jm_log_0(PlayN__s_getInstance_0()), jr_concat(PreLogUtil__sget_LOG_SUCCESS(), l_message), l_exception)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_24f278e907fa int64 = 0

