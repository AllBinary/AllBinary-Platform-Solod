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
// jpackage org.allbinary.business.installer
// jclass Initializer extends Object
// jfield Initializer logUtil userJdbcDriver userName userUserName userPassword userSchema userServer userPort historyJdbcDriver historyName historyUserName historyPassword historySchema historyServer historyPort logJdbcDriver logName logUserName logPassword logSchema logServer logPort inventoryJdbcDriver inventoryName inventoryUserName inventoryPassword inventorySchema inventoryServer inventoryPort staticPagesJdbcDriver staticPagesName staticPagesUserName staticPagesPassword staticPagesSchema staticPagesServer staticPagesPort
var Initializer__sinit int64 = 0
var Initializer__sv_MAXDB int64 = 0
func Initializer__sget_MAXDB() int64 {
	Initializer__clinit()
	return Initializer__sv_MAXDB
	return 0
}
func Initializer__sset_MAXDB(v int64) int64 {
	Initializer__clinit()
	Initializer__sv_MAXDB = v
	return v
	return 0
}
var Initializer__sv_MAX int64 = 0
func Initializer__sget_MAX() int64 {
	Initializer__clinit()
	return Initializer__sv_MAX
	return 0
}
func Initializer__sset_MAX(v int64) int64 {
	Initializer__clinit()
	Initializer__sv_MAX = v
	return v
	return 0
}
var Initializer__sv_MIN int64 = 0
func Initializer__sget_MIN() int64 {
	Initializer__clinit()
	return Initializer__sv_MIN
	return 0
}
func Initializer__sset_MIN(v int64) int64 {
	Initializer__clinit()
	Initializer__sv_MIN = v
	return v
	return 0
}
var Initializer__sv_MINPASSWORD int64 = 0
func Initializer__sget_MINPASSWORD() int64 {
	Initializer__clinit()
	return Initializer__sv_MINPASSWORD
	return 0
}
func Initializer__sset_MINPASSWORD(v int64) int64 {
	Initializer__clinit()
	Initializer__sv_MINPASSWORD = v
	return v
	return 0
}
func Initializer__clinit() int64 {
	if (Initializer__sinit != 0) {
		return 0
	}
	Initializer__sinit = 1
	Object__clinit()
	Initializer__sv_MAXDB = 30
	Initializer__sv_MAX = 16
	Initializer__sv_MIN = 4
	Initializer__sv_MINPASSWORD = 0
	return 0
	return 0
}
func Initializer__initFields(this int64) int64 {
	Initializer__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Initializer__init_1(this int64, p_map int64) int64 {
	var l_map int64 = p_map
	_ = l_map
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Initializer__initFields(this)
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_keys int64 = jm_keySet_0(l_map)
	_ = l_keys
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(l_keys)
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72888 bool = true
		_ = jfirst_N72888
		for {
			if (!jfirst_N72888) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72888 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_key int64 = jr_aget(l_keyArray, l_index)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_values int64 = jm_get_1__hS(l_map, l_key)
			_ = l_values
			if (jexc != 0) {
				break
			}
			jm_put_2__hOO(l_hashMap, jr_newString1(l_key), jr_newString1(jr_aget(l_values, 0)))
			if (jexc != 0) {
				break
			}
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cca86f727a33, "key: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_key)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7f095bf18c67, " Value: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_aget(l_values, 0))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(Initializer__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_1ff4ad8ffa51, "getFormData()"))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_1__hO(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Initializer__new_1(p_map int64) int64 {
	Initializer__clinit()
	var this int64 = jnew(jcid_Initializer, jsize_Initializer)
	_ = this
	Initializer__init_1(this, p_map)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Initializer__init_b_1(this int64, p_initHashMap int64) int64 {
	var l_initHashMap int64 = p_initHashMap
	_ = l_initHashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	Initializer__initFields(this)
	jm_getFormData_1__hO(this, l_initHashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func Initializer__new_b_1(p_initHashMap int64) int64 {
	Initializer__clinit()
	var this int64 = jnew(jcid_Initializer, jsize_Initializer)
	_ = this
	Initializer__init_b_1(this, p_initHashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func Initializer__m_getFormData_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	for {
		var l_initializerData int64 = InitializerData__s_getInstance_0()
		_ = l_initializerData
		if (jexc != 0) {
			break
		}
		Initializer__uset_userJdbcDriver(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERJDBCDRIVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_userName(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_userUserName(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERUSERNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_userPassword(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERPASSWORD(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_userSchema(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERSCHEMA(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_userServer(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERSERVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_userPort(this, jm_get_1__hS(l_hashMap, jgetf_CUSTOMERPORT(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historyJdbcDriver(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYJDBCDRIVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historyName(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historyUserName(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYUSERNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historyPassword(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYPASSWORD(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historySchema(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYSCHEMA(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historyServer(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYSERVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_historyPort(this, jm_get_1__hS(l_hashMap, jgetf_HISTORYPORT(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logJdbcDriver(this, jm_get_1__hS(l_hashMap, jgetf_LOGJDBCDRIVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logName(this, jm_get_1__hS(l_hashMap, jgetf_LOGNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logUserName(this, jm_get_1__hS(l_hashMap, jgetf_LOGUSERNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logPassword(this, jm_get_1__hS(l_hashMap, jgetf_LOGPASSWORD(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logSchema(this, jm_get_1__hS(l_hashMap, jgetf_LOGSCHEMA(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logServer(this, jm_get_1__hS(l_hashMap, jgetf_LOGSERVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_logPort(this, jm_get_1__hS(l_hashMap, jgetf_LOGPORT(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventoryJdbcDriver(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYJDBCDRIVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventoryName(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventoryUserName(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYUSERNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventoryPassword(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYPASSWORD(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventorySchema(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYSCHEMA(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventoryServer(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYSERVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_inventoryPort(this, jm_get_1__hS(l_hashMap, jgetf_INVENTORYPORT(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesJdbcDriver(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESJDBCDRIVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesName(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesUserName(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESUSERNAME(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesPassword(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESPASSWORD(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesSchema(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESSCHEMA(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesServer(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESSERVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		Initializer__uset_staticPagesPort(this, jm_get_1__hS(l_hashMap, jgetf_STATICPAGESPORT(l_initializerData)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(Initializer__uget_logUtil(this), jr_literal(&jls_5e45d3c2e016, "Unable to get form data"), this, jr_literal(&jls_1ff4ad8ffa51, "getFormData()"), l_e)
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
func Initializer__m_isJdbcDriverValid_1__pS(this int64, p_jdbcDriverClassPathString int64) int64 {
	var l_jdbcDriverClassPathString int64 = p_jdbcDriverClassPathString
	_ = l_jdbcDriverClassPathString
	for {
		jm_newInstance_0(Class__s_forName_1__hS(l_jdbcDriverClassPathString))
		if (jexc != 0) {
			break
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(Initializer__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_IS_VALID(l_commonStrings), l_e)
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
func Initializer__m_isValid_0(this int64) int64 {
	var l_isValid int64 = 1
	_ = l_isValid
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_userJdbcDriver(this)))) {
		l_isValid = 0
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_userName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_userUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_userPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_historyJdbcDriver(this)))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_historyName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_historyUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_historyPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_logJdbcDriver(this)))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_logName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_logUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_logPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_inventoryJdbcDriver(this)))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_inventoryName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_inventoryUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_inventoryPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_staticPagesJdbcDriver(this)))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_staticPagesName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_staticPagesUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_staticPagesPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		l_isValid = 0
	}
	return l_isValid
	return 0
	return 0
}
func Initializer__m_getJdbcDriverValidationInfo_1__pS(this int64, p_jdbcDriver int64) int64 {
	var l_jdbcDriver int64 = p_jdbcDriver
	_ = l_jdbcDriver
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2d9e66589b7c, "The JDBC driver ("))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_jdbcDriver)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c05e38f0ced5, ") you have provided is not valid.<br/>"))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func Initializer__m_getJdbcDriverSolutionInfo_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ffe35bcc80b1, "The following describes the possible problems and solutions regarding the Jdbc Driver error(s):<p/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d56b61ec1dd4, "1. A JDBC driver you specified is not in your classpath.<br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4b9c84fc4565, "Solution 1: Move the JDBC driver into any directory specified in the existing classpath. <br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e646a011197f, "Solution 2: Add the directory that contains the JDBC driver to the classpath.<br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3b3e00c38dce, "Solution 3: Add the JDBC driver to the WEB-INF/lib directory where you installed this webapp.<br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_de397b6dd397, "2. The JDBC driver you specified does not exit.<br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e20ddd3cb93e, "Solution: Get a JDBC driver. <br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c7affea32187, "3. The JDBC driver you specified is not valid.<br/>"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c84dcbdcd97a, "Solution: Use a valid JDBC driver.<p/>"))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func Initializer__m_getInvalidInfo_0(this int64) int64 {
	var l_isJdbcDriversValid int64 = 1
	_ = l_isJdbcDriversValid
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_userJdbcDriver(this)))) {
		l_isJdbcDriversValid = 0
		jm_append_1(l_stringBuffer, jr_strOf(jm_getJdbcDriverValidationInfo_1__hS(this, Initializer__uget_userJdbcDriver(this))))
		if (jexc != 0) {
			return 0
		}
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_userName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_c3c6c702753e, "User db name should be < "), jr_strOfLong(Initializer__sget_MAXDB())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_userUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_112e1a0b2448, "User db username should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_userPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_bf7bdd3cd555, "User DB password should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MINPASSWORD())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_historyJdbcDriver(this)))) {
		l_isJdbcDriversValid = 0
		jm_append_1(l_stringBuffer, jr_strOf(jm_getJdbcDriverValidationInfo_1__hS(this, Initializer__uget_historyJdbcDriver(this))))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_historyName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_e2c4096eb869, "History db should be < "), jr_strOfLong(Initializer__sget_MAXDB())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_historyUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_31d24441d47f, "History db username should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_historyPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_2cd1e563c3c0, "History db password should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MINPASSWORD())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_logJdbcDriver(this)))) {
		l_isJdbcDriversValid = 0
		jm_append_1(l_stringBuffer, jr_strOf(jm_getJdbcDriverValidationInfo_1__hS(this, Initializer__uget_logJdbcDriver(this))))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_logName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_f728e7932c84, "Log db should be < "), jr_strOfLong(Initializer__sget_MAXDB())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_logUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_613a233dc407, "Log db username should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_logPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_aa9f7b22b50d, "Log db password should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MINPASSWORD())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_inventoryJdbcDriver(this)))) {
		l_isJdbcDriversValid = 0
		jm_append_1(l_stringBuffer, jr_strOf(jm_getJdbcDriverValidationInfo_1__hS(this, Initializer__uget_inventoryJdbcDriver(this))))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_inventoryName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_95b6a791ea6f, "Inventory db should be < "), jr_strOfLong(Initializer__sget_MAXDB())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_inventoryUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_99a89d6e62ff, "Inventory db username should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_inventoryPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_95d7787c031c, "Inventory DB password should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MINPASSWORD())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, Initializer__uget_staticPagesJdbcDriver(this)))) {
		l_isJdbcDriversValid = 0
		jm_append_1(l_stringBuffer, jr_strOf(jm_getJdbcDriverValidationInfo_1__hS(this, Initializer__uget_staticPagesJdbcDriver(this))))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_staticPagesName(this), Initializer__sget_MIN(), Initializer__sget_MAXDB()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_cd22b25a8ca4, "Static Pages db should be < "), jr_strOfLong(Initializer__sget_MAXDB())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, Initializer__uget_staticPagesUserName(this), Initializer__sget_MIN(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_990114af7140, "Static Pages db username should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, Initializer__uget_staticPagesPassword(this), Initializer__sget_MINPASSWORD(), Initializer__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_38f32a3991f1, "Static Pages DB password should be < "), jr_strOfLong(Initializer__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(Initializer__sget_MINPASSWORD())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(l_isJdbcDriversValid)) {
		jm_append_1(l_stringBuffer, jr_strOf(Initializer__u_getJdbcDriverSolutionInfo_0(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func Initializer__m_set_0(this int64) int64 {
	jm_putF_3__hSOS(Initializer__uget_logUtil(this), jr_literal(&jls_1341aa3b77b9, "Creating DB connection files"), this, jr_literal(&jls_e5bd456ecf58, "set()"))
	if (jexc != 0) {
		return 0
	}
	var l_userDbInitInfo int64 = UserDbInitInfo__new_1(0)
	_ = l_userDbInitInfo
	if (jexc != 0) {
		return 0
	}
	jm_setJdbcDriver_1__hS(l_userDbInitInfo, Initializer__uget_userJdbcDriver(this))
	if (jexc != 0) {
		return 0
	}
	jm_setName_1__hS(l_userDbInitInfo, Initializer__uget_userName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setUserName_1__hS(l_userDbInitInfo, Initializer__uget_userUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPassword_1__hS(l_userDbInitInfo, Initializer__uget_userPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSchema_1__hS(l_userDbInitInfo, Initializer__uget_userSchema(this))
	if (jexc != 0) {
		return 0
	}
	jm_setServer_1__hS(l_userDbInitInfo, Initializer__uget_userServer(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPort_1__hS(l_userDbInitInfo, Initializer__uget_userPort(this))
	if (jexc != 0) {
		return 0
	}
	jm_setHasRead_1__hZ(l_userDbInitInfo, 1)
	if (jexc != 0) {
		return 0
	}
	jm_write_0(l_userDbInitInfo)
	if (jexc != 0) {
		return 0
	}
	var l_historyDbInitInfo int64 = HistoryDbInitInfo__new_1(0)
	_ = l_historyDbInitInfo
	if (jexc != 0) {
		return 0
	}
	jm_setJdbcDriver_1__hS(l_historyDbInitInfo, Initializer__uget_historyJdbcDriver(this))
	if (jexc != 0) {
		return 0
	}
	jm_setName_1__hS(l_historyDbInitInfo, Initializer__uget_historyName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setUserName_1__hS(l_historyDbInitInfo, Initializer__uget_historyUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPassword_1__hS(l_historyDbInitInfo, Initializer__uget_historyPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSchema_1__hS(l_historyDbInitInfo, Initializer__uget_historySchema(this))
	if (jexc != 0) {
		return 0
	}
	jm_setServer_1__hS(l_historyDbInitInfo, Initializer__uget_historyServer(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPort_1__hS(l_historyDbInitInfo, Initializer__uget_historyPort(this))
	if (jexc != 0) {
		return 0
	}
	jm_setHasRead_1__hZ(l_historyDbInitInfo, 1)
	if (jexc != 0) {
		return 0
	}
	jm_write_0(l_historyDbInitInfo)
	if (jexc != 0) {
		return 0
	}
	var l_logDbInitInfo int64 = LogDbInitInfo__new_1(0)
	_ = l_logDbInitInfo
	if (jexc != 0) {
		return 0
	}
	jm_setJdbcDriver_1__hS(l_logDbInitInfo, Initializer__uget_logJdbcDriver(this))
	if (jexc != 0) {
		return 0
	}
	jm_setName_1__hS(l_logDbInitInfo, Initializer__uget_logName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setUserName_1__hS(l_logDbInitInfo, Initializer__uget_logUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPassword_1__hS(l_logDbInitInfo, Initializer__uget_logPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSchema_1__hS(l_logDbInitInfo, Initializer__uget_logSchema(this))
	if (jexc != 0) {
		return 0
	}
	jm_setServer_1__hS(l_logDbInitInfo, Initializer__uget_logServer(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPort_1__hS(l_logDbInitInfo, Initializer__uget_logPort(this))
	if (jexc != 0) {
		return 0
	}
	jm_setHasRead_1__hZ(l_logDbInitInfo, 1)
	if (jexc != 0) {
		return 0
	}
	jm_write_0(l_logDbInitInfo)
	if (jexc != 0) {
		return 0
	}
	var l_staticPagesDbInitInfo int64 = StaticPagesDbInitInfo__new_1(0)
	_ = l_staticPagesDbInitInfo
	if (jexc != 0) {
		return 0
	}
	jm_setJdbcDriver_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesJdbcDriver(this))
	if (jexc != 0) {
		return 0
	}
	jm_setName_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setUserName_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPassword_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSchema_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesSchema(this))
	if (jexc != 0) {
		return 0
	}
	jm_setServer_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesServer(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPort_1__hS(l_staticPagesDbInitInfo, Initializer__uget_staticPagesPort(this))
	if (jexc != 0) {
		return 0
	}
	jm_setHasRead_1__hZ(l_staticPagesDbInitInfo, 1)
	if (jexc != 0) {
		return 0
	}
	jm_write_0(l_staticPagesDbInitInfo)
	if (jexc != 0) {
		return 0
	}
	var l_inventoryDbInitInfo int64 = InventoryDbInitInfo__new_1(0)
	_ = l_inventoryDbInitInfo
	if (jexc != 0) {
		return 0
	}
	jm_setJdbcDriver_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventoryJdbcDriver(this))
	if (jexc != 0) {
		return 0
	}
	jm_setName_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventoryName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setUserName_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventoryUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPassword_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventoryPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSchema_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventorySchema(this))
	if (jexc != 0) {
		return 0
	}
	jm_setServer_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventoryServer(this))
	if (jexc != 0) {
		return 0
	}
	jm_setPort_1__hS(l_inventoryDbInitInfo, Initializer__uget_inventoryPort(this))
	if (jexc != 0) {
		return 0
	}
	jm_setHasRead_1__hZ(l_inventoryDbInitInfo, 1)
	if (jexc != 0) {
		return 0
	}
	jm_write_0(l_inventoryDbInitInfo)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(Initializer__uget_logUtil(this), jr_literal(&jls_48970412a6a7, "Created DB connection files"), this, jr_literal(&jls_e5bd456ecf58, "set()"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_cca86f727a33 int64 = 0
var jls_7f095bf18c67 int64 = 0
var jls_1ff4ad8ffa51 int64 = 0
var jls_5e45d3c2e016 int64 = 0
var jls_2d9e66589b7c int64 = 0
var jls_c05e38f0ced5 int64 = 0
var jls_ffe35bcc80b1 int64 = 0
var jls_d56b61ec1dd4 int64 = 0
var jls_4b9c84fc4565 int64 = 0
var jls_e646a011197f int64 = 0
var jls_3b3e00c38dce int64 = 0
var jls_de397b6dd397 int64 = 0
var jls_e20ddd3cb93e int64 = 0
var jls_c7affea32187 int64 = 0
var jls_c84dcbdcd97a int64 = 0
var jls_c3c6c702753e int64 = 0
var jls_a3a259da336e int64 = 0
var jls_1cd780692638 int64 = 0
var jls_112e1a0b2448 int64 = 0
var jls_bf7bdd3cd555 int64 = 0
var jls_e2c4096eb869 int64 = 0
var jls_31d24441d47f int64 = 0
var jls_2cd1e563c3c0 int64 = 0
var jls_f728e7932c84 int64 = 0
var jls_613a233dc407 int64 = 0
var jls_aa9f7b22b50d int64 = 0
var jls_95b6a791ea6f int64 = 0
var jls_99a89d6e62ff int64 = 0
var jls_95d7787c031c int64 = 0
var jls_cd22b25a8ca4 int64 = 0
var jls_990114af7140 int64 = 0
var jls_38f32a3991f1 int64 = 0
var jls_1341aa3b77b9 int64 = 0
var jls_e5bd456ecf58 int64 = 0
var jls_48970412a6a7 int64 = 0

