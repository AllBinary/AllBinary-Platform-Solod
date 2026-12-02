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
// jclass InitInfo extends Object
// jfield InitInfo TESTING MAINPATH TESTHTMLPATH testing mainPath testHtmlPath hasRead
var InitInfo__sinit int64 = 0
var InitInfo__sv_instance int64 = 0
func InitInfo__sget_instance() int64 {
	InitInfo__clinit()
	return InitInfo__sv_instance
	return 0
}
func InitInfo__sset_instance(v int64) int64 {
	InitInfo__clinit()
	InitInfo__sv_instance = v
	return v
	return 0
}
func InitInfo__clinit() int64 {
	if (InitInfo__sinit != 0) {
		return 0
	}
	InitInfo__sinit = 1
	Object__clinit()
	InitInfo__sv_instance = InitInfo__new_0()
	return 0
	return 0
}
func InitInfo__initFields(this int64) int64 {
	InitInfo__uset_TESTING(this, jr_literal(&jls_776028716dd5, "TESTING"))
	if (jexc != 0) {
		return 0
	}
	InitInfo__uset_MAINPATH(this, jr_literal(&jls_e348dfe9f23a, "MAINPATH"))
	if (jexc != 0) {
		return 0
	}
	InitInfo__uset_TESTHTMLPATH(this, jr_literal(&jls_290074662d00, "TESTHTMLPATH"))
	if (jexc != 0) {
		return 0
	}
	InitInfo__uset_testing(this, 0)
	if (jexc != 0) {
		return 0
	}
	InitInfo__uset_mainPath(this, 0)
	if (jexc != 0) {
		return 0
	}
	InitInfo__uset_testHtmlPath(this, 0)
	if (jexc != 0) {
		return 0
	}
	InitInfo__uset_hasRead(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfo__s_getInstance_0() int64 {
	InitInfo__clinit()
	return InitInfo__sget_instance()
	return 0
	return 0
}
func InitInfo__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitInfo__initFields(this)
	return 0
	return 0
}
func InitInfo__new_0() int64 {
	InitInfo__clinit()
	var this int64 = jnew(jcid_InitInfo, jsize_InitInfo)
	_ = this
	InitInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitInfo__m_set_0(this int64) int64 {
	for {
		var l_initInfoEntity int64 = InitInfoEntity__new_0()
		_ = l_initInfoEntity
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_put_3__hSSS(jr_literal(&jls_ddda15e0753b, "created entity"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_e5bd456ecf58, "set()"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_is_0(l_initInfoEntity))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_put_3__hSSS(jr_literal(&jls_41d09310aed9, "adding"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_e5bd456ecf58, "set()"))
				if (jexc != 0) {
					break
				}
			}
			jm_add_0(l_initInfoEntity)
			if (jexc != 0) {
				break
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_put_3__hSSS(jr_literal(&jls_d6b2337271d4, "update"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_e5bd456ecf58, "set()"))
				if (jexc != 0) {
					break
				}
			}
			jm_update_0(l_initInfoEntity)
			if (jexc != 0) {
				break
			}
		}
		InitInfo__uset_hasRead(this, 0)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_literal(&jls_66eec6bc0ddf, "error"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_e5bd456ecf58, "set()"), l_e)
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
func InitInfo__m_set_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	for {
		InitInfo__uset_testing(this, jm_get_1__hS(l_hashMap, InitInfo__uget_TESTING(this)))
		if (jexc != 0) {
			break
		}
		InitInfo__uset_mainPath(this, AbPath__new_2(jm_get_1__hS(l_hashMap, InitInfo__uget_MAINPATH(this)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		InitInfo__uset_testHtmlPath(this, AbPath__new_2(jm_get_1__hS(l_hashMap, InitInfo__uget_TESTHTMLPATH(this)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_literal(&jls_66eec6bc0ddf, "error"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_e5bd456ecf58, "set()"), l_e)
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
func InitInfo__m_get_0(this int64) int64 {
	for {
		InitInfo__uset_testing(this, 0)
		InitInfo__uset_mainPath(this, 0)
		InitInfo__uset_testHtmlPath(this, 0)
		var l_initInfoEntity int64 = InitInfoEntity__new_0()
		_ = l_initInfoEntity
		if (jexc != 0) {
			break
		}
		jm_get_0(l_initInfoEntity)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_literal(&jls_66eec6bc0ddf, "error"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_e5bd456ecf58, "set()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfo__m_setHasRead_1__pZ(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	InitInfo__uset_hasRead(this, l_value)
	return 0
	return 0
}
func InitInfo__m_updateIfNeeded_0(this int64) int64 {
	for {
		if jt(jnot(InitInfo__uget_hasRead(this))) {
			InitInfo__uset_hasRead(this, 1)
			jm_get_0(this)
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_literal(&jls_66eec6bc0ddf, "error"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_913ba55aa1bd, "updateIfNeeded()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfo__m_isTesting_0(this int64) int64 {
	for {
		jm_updateIfNeeded_0(this)
		if (jexc != 0) {
			break
		}
		return jm_getFromString_1__hS(BooleanUtil__s_getInstance_0(), InitInfo__uget_testing(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_literal(&jls_66eec6bc0ddf, "error"), jr_literal(&jls_b904efdc5b18, "InitInfo"), jr_literal(&jls_913ba55aa1bd, "updateIfNeeded()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfo__m_getTesting_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	return InitInfo__uget_testing(this)
	return 0
	return 0
}
func InitInfo__m_getTestHtmlPath_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((InitInfo__uget_testHtmlPath(this) != 0))) {
		return jm_toString_0(InitInfo__uget_testHtmlPath(this))
	} else {
		return 0
	}
	return 0
	return 0
}
func InitInfo__m_getMainPath_0(this int64) int64 {
	jm_updateIfNeeded_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((InitInfo__uget_mainPath(this) != 0))) {
		return jm_toString_0(InitInfo__uget_mainPath(this))
	} else {
		return 0
	}
	return 0
	return 0
}
func InitInfo__m_setTesting_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	InitInfo__uset_testing(this, l_value)
	return 0
	return 0
}
func InitInfo__m_setTestHtmlPath_1__pO(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	InitInfo__uset_testHtmlPath(this, l_value)
	return 0
	return 0
}
func InitInfo__m_setMainPath_1__pO(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	InitInfo__uset_mainPath(this, l_value)
	return 0
	return 0
}
func InitInfo__m_isMainPathValid_1__pO(this int64, p_abPath int64) int64 {
	var l_abPath int64 = p_abPath
	_ = l_abPath
	return 1
	return 0
	return 0
}
func InitInfo__m_isTestHtmlPathValid_1__pO(this int64, p_abPath int64) int64 {
	var l_abPath int64 = p_abPath
	_ = l_abPath
	return 1
	return 0
	return 0
}
func InitInfo__m_isTestingValid_1__pS(this int64, p_testing int64) int64 {
	var l_testing int64 = p_testing
	_ = l_testing
	return jm_isStringBoolean_1__hS(BooleanUtil__s_getInstance_0(), l_testing)
	return 0
	return 0
}
func InitInfo__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, InitInfo__uget_TESTING(this), jm_getTesting_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, InitInfo__uget_MAINPATH(this), jm_getMainPath_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, InitInfo__uget_TESTHTMLPATH(this), jm_getTestHtmlPath_0(this))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
var jls_776028716dd5 int64 = 0
var jls_e348dfe9f23a int64 = 0
var jls_290074662d00 int64 = 0
var jls_ddda15e0753b int64 = 0
var jls_b904efdc5b18 int64 = 0
var jls_e5bd456ecf58 int64 = 0
var jls_41d09310aed9 int64 = 0
var jls_d6b2337271d4 int64 = 0
var jls_66eec6bc0ddf int64 = 0
var jls_913ba55aa1bd int64 = 0

