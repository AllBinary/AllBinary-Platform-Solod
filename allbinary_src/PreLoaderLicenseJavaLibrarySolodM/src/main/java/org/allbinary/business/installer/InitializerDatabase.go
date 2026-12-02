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
// jclass InitializerDatabase extends Object
// jfield InitializerDatabase logUtil adminDbUserName adminDbPassword adminJdbcDriver adminSchema adminServer adminPort initDb
var InitializerDatabase__sinit int64 = 0
var InitializerDatabase__sv_MAXDB int64 = 0
func InitializerDatabase__sget_MAXDB() int64 {
	InitializerDatabase__clinit()
	return InitializerDatabase__sv_MAXDB
	return 0
}
func InitializerDatabase__sset_MAXDB(v int64) int64 {
	InitializerDatabase__clinit()
	InitializerDatabase__sv_MAXDB = v
	return v
	return 0
}
var InitializerDatabase__sv_MAX int64 = 0
func InitializerDatabase__sget_MAX() int64 {
	InitializerDatabase__clinit()
	return InitializerDatabase__sv_MAX
	return 0
}
func InitializerDatabase__sset_MAX(v int64) int64 {
	InitializerDatabase__clinit()
	InitializerDatabase__sv_MAX = v
	return v
	return 0
}
var InitializerDatabase__sv_MIN int64 = 0
func InitializerDatabase__sget_MIN() int64 {
	InitializerDatabase__clinit()
	return InitializerDatabase__sv_MIN
	return 0
}
func InitializerDatabase__sset_MIN(v int64) int64 {
	InitializerDatabase__clinit()
	InitializerDatabase__sv_MIN = v
	return v
	return 0
}
var InitializerDatabase__sv_MINPASSWORD int64 = 0
func InitializerDatabase__sget_MINPASSWORD() int64 {
	InitializerDatabase__clinit()
	return InitializerDatabase__sv_MINPASSWORD
	return 0
}
func InitializerDatabase__sset_MINPASSWORD(v int64) int64 {
	InitializerDatabase__clinit()
	InitializerDatabase__sv_MINPASSWORD = v
	return v
	return 0
}
func InitializerDatabase__clinit() int64 {
	if (InitializerDatabase__sinit != 0) {
		return 0
	}
	InitializerDatabase__sinit = 1
	Object__clinit()
	InitializerDatabase__sv_MAXDB = 30
	InitializerDatabase__sv_MAX = 16
	InitializerDatabase__sv_MIN = 4
	InitializerDatabase__sv_MINPASSWORD = 0
	return 0
	return 0
}
func InitializerDatabase__initFields(this int64) int64 {
	InitializerDatabase__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerDatabase__init_2(this int64, p_abeClientInformation int64, p_map int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_map int64 = p_map
	_ = l_map
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitializerDatabase__initFields(this)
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
		var jfirst_N71897 bool = true
		_ = jfirst_N71897
		for {
			if (!jfirst_N71897) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71897 = false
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
			jm_putF_3__hSOS(InitializerDatabase__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_1ff4ad8ffa51, "getFormData()"))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_2__hOO(this, l_abeClientInformation, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerDatabase__new_2(p_abeClientInformation int64, p_map int64) int64 {
	InitializerDatabase__clinit()
	var this int64 = jnew(jcid_InitializerDatabase, jsize_InitializerDatabase)
	_ = this
	InitializerDatabase__init_2(this, p_abeClientInformation, p_map)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitializerDatabase__init_b_2(this int64, p_abeClientInformation int64, p_initHashMap int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_initHashMap int64 = p_initHashMap
	_ = l_initHashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitializerDatabase__initFields(this)
	jm_getFormData_2__hOO(this, l_abeClientInformation, l_initHashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerDatabase__new_b_2(p_abeClientInformation int64, p_initHashMap int64) int64 {
	InitializerDatabase__clinit()
	var this int64 = jnew(jcid_InitializerDatabase, jsize_InitializerDatabase)
	_ = this
	InitializerDatabase__init_b_2(this, p_abeClientInformation, p_initHashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitializerDatabase__m_getFormData_2__pOO(this int64, p_abeClientInformation int64, p_hashMap int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	for {
		var l_initializerData int64 = InitializerData__s_getInstance_0()
		_ = l_initializerData
		if (jexc != 0) {
			break
		}
		jm_setAdminDbUserName_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_DBUSER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		jm_setAdminDbPassword_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_DBPASSWORD(l_initializerData)))
		if (jexc != 0) {
			break
		}
		jm_setAdminJdbcDriver_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_ADMINJDBCDRIVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		jm_setAdminSchema_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_ADMINSCHEMA(l_initializerData)))
		if (jexc != 0) {
			break
		}
		jm_setAdminServer_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_ADMINSERVER(l_initializerData)))
		if (jexc != 0) {
			break
		}
		jm_setAdminPort_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_ADMINPORT(l_initializerData)))
		if (jexc != 0) {
			break
		}
		var l_dbConnectionInfo int64 = DbConnectionInfo__new_0()
		_ = l_dbConnectionInfo
		if (jexc != 0) {
			break
		}
		var l_adminDbName int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
		_ = l_adminDbName
		if (jexc != 0) {
			break
		}
		jm_setJdbcDriver_1__hO(l_dbConnectionInfo, InitializerDatabase__u_getAdminJdbcDriver_0(this))
		if (jexc != 0) {
			break
		}
		jm_setName_1__hS(l_dbConnectionInfo, l_adminDbName)
		if (jexc != 0) {
			break
		}
		jm_setUserName_1__hO(l_dbConnectionInfo, InitializerDatabase__u_getAdminDbUserName_0(this))
		if (jexc != 0) {
			break
		}
		jm_setPassword_1__hO(l_dbConnectionInfo, InitializerDatabase__u_getAdminDbPassword_0(this))
		if (jexc != 0) {
			break
		}
		jm_setSchema_1__hO(l_dbConnectionInfo, InitializerDatabase__u_getAdminSchema_0(this))
		if (jexc != 0) {
			break
		}
		jm_setServer_1__hO(l_dbConnectionInfo, InitializerDatabase__u_getAdminServer_0(this))
		if (jexc != 0) {
			break
		}
		jm_setPort_1__hO(l_dbConnectionInfo, InitializerDatabase__u_getAdminPort_0(this))
		if (jexc != 0) {
			break
		}
		InitializerDatabase__uset_initDb(this, DynamicInitDb__new_2(l_abeClientInformation, l_dbConnectionInfo))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(InitializerDatabase__uget_logUtil(this), jr_literal(&jls_5e45d3c2e016, "Unable to get form data"), this, jr_literal(&jls_1ff4ad8ffa51, "getFormData()"), l_e)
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
func InitializerDatabase__m_isJdbcDriverValid_1__pS(this int64, p_jdbcDriverClassPathString int64) int64 {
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
			jm_put_4__hSOSU(InitializerDatabase__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_IS_VALID(l_commonStrings), l_e)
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
func InitializerDatabase__m_isValid_0(this int64) int64 {
	var l_isValid int64 = 1
	_ = l_isValid
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, InitializerDatabase__uget_adminJdbcDriver(this)))) {
		l_isValid = 0
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, InitializerDatabase__uget_adminDbUserName(this), InitializerDatabase__sget_MIN(), InitializerDatabase__sget_MAX()))) {
		l_isValid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, InitializerDatabase__uget_adminDbPassword(this), InitializerDatabase__sget_MINPASSWORD(), InitializerDatabase__sget_MAX()))) {
		l_isValid = 0
	}
	return l_isValid
	return 0
	return 0
}
func InitializerDatabase__m_getJdbcDriverValidationInfo_1__pS(this int64, p_jdbcDriver int64) int64 {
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
func InitializerDatabase__m_getInvalidInfo_0(this int64) int64 {
	var l_isValid int64 = 1
	_ = l_isValid
	var l_isJdbcDriversValid int64 = 1
	_ = l_isJdbcDriversValid
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isJdbcDriverValid_1__hS(this, InitializerDatabase__uget_adminJdbcDriver(this)))) {
		l_isJdbcDriversValid = 0
		jm_append_1(l_stringBuffer, jr_strOf(jm_getJdbcDriverValidationInfo_1__hO(this, jm_getAdminJdbcDriver_0(this))))
		if (jexc != 0) {
			return 0
		}
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, InitializerDatabase__uget_adminDbUserName(this), InitializerDatabase__sget_MIN(), InitializerDatabase__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_b8682a2784ce, "Admin username should be < "), jr_strOfLong(InitializerDatabase__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(InitializerDatabase__sget_MIN())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, InitializerDatabase__uget_adminDbPassword(this), InitializerDatabase__sget_MINPASSWORD(), InitializerDatabase__sget_MAX()))) {
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_f6c7e51ee41b, "Admin password should be < "), jr_strOfLong(InitializerDatabase__sget_MAX())), jr_literal(&jls_a3a259da336e, " and > ")), jr_strOfLong(InitializerDatabase__sget_MINPASSWORD())), jr_literal(&jls_1cd780692638, " characters in length.<br />")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jnot(l_isJdbcDriversValid)) {
		jm_append_1__hS(l_stringBuffer, jm_getJdbcDriverSolutionInfo_0(InitializerData__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func InitializerDatabase__m_createUsers_0(this int64) int64 {
	for {
		jm_addUsers_0(InitializerDatabase__uget_initDb(this))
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
		jm_put_4__hSOSU(InitializerDatabase__uget_logUtil(this), jr_literal(&jls_6279e994d7aa, "Unable to Create Users"), this, jr_literal(&jls_039684165211, "createUsers()"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerDatabase__m_createDatabases_0(this int64) int64 {
	for {
		jm_addDatabases_0(InitializerDatabase__uget_initDb(this))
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
		jm_put_4__hSOSU(InitializerDatabase__uget_logUtil(this), jr_literal(&jls_77f054090678, "Unable to Create Databases"), this, jr_literal(&jls_d95680200077, "createDatabases()"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerDatabase__m_createTables_0(this int64) int64 {
	for {
		jm_addTables_0(InitializerDatabase__uget_initDb(this))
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
		jm_put_4__hSOSU(InitializerDatabase__uget_logUtil(this), jr_literal(&jls_70fee2136801, "Unable to Create Tables"), this, jr_literal(&jls_b643e5514d2b, "createTables()"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerDatabase__m_getAdminDbUserName_0(this int64) int64 {
	return InitializerDatabase__uget_adminDbUserName(this)
	return 0
	return 0
}
func InitializerDatabase__m_setAdminDbUserName_1__pS(this int64, p_adminDbUserName int64) int64 {
	var l_adminDbUserName int64 = p_adminDbUserName
	_ = l_adminDbUserName
	InitializerDatabase__uset_adminDbUserName(this, l_adminDbUserName)
	return 0
	return 0
}
func InitializerDatabase__m_getAdminDbPassword_0(this int64) int64 {
	return InitializerDatabase__uget_adminDbPassword(this)
	return 0
	return 0
}
func InitializerDatabase__m_setAdminDbPassword_1__pS(this int64, p_adminDbPassword int64) int64 {
	var l_adminDbPassword int64 = p_adminDbPassword
	_ = l_adminDbPassword
	InitializerDatabase__uset_adminDbPassword(this, l_adminDbPassword)
	return 0
	return 0
}
func InitializerDatabase__m_getAdminJdbcDriver_0(this int64) int64 {
	return InitializerDatabase__uget_adminJdbcDriver(this)
	return 0
	return 0
}
func InitializerDatabase__m_setAdminJdbcDriver_1__pS(this int64, p_adminJdbcDriver int64) int64 {
	var l_adminJdbcDriver int64 = p_adminJdbcDriver
	_ = l_adminJdbcDriver
	InitializerDatabase__uset_adminJdbcDriver(this, l_adminJdbcDriver)
	return 0
	return 0
}
func InitializerDatabase__m_getAdminSchema_0(this int64) int64 {
	return InitializerDatabase__uget_adminSchema(this)
	return 0
	return 0
}
func InitializerDatabase__m_setAdminSchema_1__pS(this int64, p_adminSchema int64) int64 {
	var l_adminSchema int64 = p_adminSchema
	_ = l_adminSchema
	InitializerDatabase__uset_adminSchema(this, l_adminSchema)
	return 0
	return 0
}
func InitializerDatabase__m_getAdminServer_0(this int64) int64 {
	return InitializerDatabase__uget_adminServer(this)
	return 0
	return 0
}
func InitializerDatabase__m_setAdminServer_1__pS(this int64, p_adminServer int64) int64 {
	var l_adminServer int64 = p_adminServer
	_ = l_adminServer
	InitializerDatabase__uset_adminServer(this, l_adminServer)
	return 0
	return 0
}
func InitializerDatabase__m_getAdminPort_0(this int64) int64 {
	return InitializerDatabase__uget_adminPort(this)
	return 0
	return 0
}
func InitializerDatabase__m_setAdminPort_1__pS(this int64, p_adminPort int64) int64 {
	var l_adminPort int64 = p_adminPort
	_ = l_adminPort
	InitializerDatabase__uset_adminPort(this, l_adminPort)
	return 0
	return 0
}
var jls_cca86f727a33 int64 = 0
var jls_7f095bf18c67 int64 = 0
var jls_1ff4ad8ffa51 int64 = 0
var jls_5e45d3c2e016 int64 = 0
var jls_2d9e66589b7c int64 = 0
var jls_c05e38f0ced5 int64 = 0
var jls_b8682a2784ce int64 = 0
var jls_a3a259da336e int64 = 0
var jls_1cd780692638 int64 = 0
var jls_f6c7e51ee41b int64 = 0
var jls_6279e994d7aa int64 = 0
var jls_039684165211 int64 = 0
var jls_77f054090678 int64 = 0
var jls_d95680200077 int64 = 0
var jls_70fee2136801 int64 = 0
var jls_b643e5514d2b int64 = 0

