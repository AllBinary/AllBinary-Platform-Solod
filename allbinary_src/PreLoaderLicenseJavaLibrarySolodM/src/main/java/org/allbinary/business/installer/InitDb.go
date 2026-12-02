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
// jclass InitDb extends Object
// jfield InitDb anyType METHOD_CALL_GET_HOST_NAME METHOD_CALL_ADD_USERS METHOD_CALL_ADD_DATABASES METHOD_CALL_ADD_TABLES METHOD_CALL_TEMP_MAIN_PATH METHOD_CALL_MAIN_PATH
var InitDb__sinit int64 = 0
func InitDb__clinit() int64 {
	if (InitDb__sinit != 0) {
		return 0
	}
	InitDb__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InitDb__initFields(this int64) int64 {
	InitDb__uset_METHOD_CALL_GET_HOST_NAME(this, jr_literal(&jls_c7ba556f430a, "getHostName"))
	if (jexc != 0) {
		return 0
	}
	InitDb__uset_METHOD_CALL_ADD_USERS(this, jr_literal(&jls_812dbeb0ffd2, "addUsers"))
	if (jexc != 0) {
		return 0
	}
	InitDb__uset_METHOD_CALL_ADD_DATABASES(this, jr_literal(&jls_7e336e37ffe3, "addDatabases"))
	if (jexc != 0) {
		return 0
	}
	InitDb__uset_METHOD_CALL_ADD_TABLES(this, jr_literal(&jls_3b78c0680ba8, "addTables"))
	if (jexc != 0) {
		return 0
	}
	InitDb__uset_METHOD_CALL_TEMP_MAIN_PATH(this, jr_literal(&jls_d57afa84b644, "useTemporaryMainPath"))
	if (jexc != 0) {
		return 0
	}
	InitDb__uset_METHOD_CALL_MAIN_PATH(this, jr_literal(&jls_f2bdbf2effda, "useNormalMainPath"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitDb__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitDb__initFields(this)
	return 0
	return 0
}
func InitDb__new_0() int64 {
	InitDb__clinit()
	var this int64 = jnew(jcid_InitDb, jsize_InitDb)
	_ = this
	InitDb__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitDb__init_1(this int64, p_dbConnectionInfo int64) int64 {
	var l_dbConnectionInfo int64 = p_dbConnectionInfo
	_ = l_dbConnectionInfo
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitDb__initFields(this)
	return 0
	return 0
}
func InitDb__new_1(p_dbConnectionInfo int64) int64 {
	InitDb__clinit()
	var this int64 = jnew(jcid_InitDb, jsize_InitDb)
	_ = this
	InitDb__init_1(this, p_dbConnectionInfo)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitDb__m_setHelper_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	InitDb__uset_anyType(this, l_anyType)
	return 0
	return 0
}
func InitDb__m_getHelper_0(this int64) int64 {
	return InitDb__uget_anyType(this)
	return 0
	return 0
}
func InitDb__m_getHostName_0(this int64) int64 {
	for {
		var l_dynamicClass int64 = jr_classNameOf(InitDb__uget_anyType(this))
		_ = l_dynamicClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_dynamicClass, InitDb__uget_METHOD_CALL_GET_HOST_NAME(this), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, InitDb__uget_anyType(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitDb__m_addUsers_0(this int64) int64 {
	for {
		var l_dynamicClass int64 = jr_classNameOf(InitDb__uget_anyType(this))
		_ = l_dynamicClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_dynamicClass, InitDb__uget_METHOD_CALL_ADD_USERS(this), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, InitDb__uget_anyType(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitDb__m_addDatabases_0(this int64) int64 {
	for {
		var l_dynamicClass int64 = jr_classNameOf(InitDb__uget_anyType(this))
		_ = l_dynamicClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_dynamicClass, InitDb__uget_METHOD_CALL_ADD_DATABASES(this), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, InitDb__uget_anyType(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitDb__m_addTables_0(this int64) int64 {
	for {
		var l_dynamicClass int64 = jr_classNameOf(InitDb__uget_anyType(this))
		_ = l_dynamicClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_dynamicClass, InitDb__uget_METHOD_CALL_ADD_TABLES(this), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, InitDb__uget_anyType(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitDb__m_useTemporaryMainPath_0(this int64) int64 {
	for {
		var l_dynamicClass int64 = jr_classNameOf(InitDb__uget_anyType(this))
		_ = l_dynamicClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_dynamicClass, InitDb__uget_METHOD_CALL_TEMP_MAIN_PATH(this), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, InitDb__uget_anyType(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitDb__m_useNormalMainPath_0(this int64) int64 {
	for {
		var l_dynamicClass int64 = jr_classNameOf(InitDb__uget_anyType(this))
		_ = l_dynamicClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_dynamicClass, InitDb__uget_METHOD_CALL_MAIN_PATH(this), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, InitDb__uget_anyType(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_c7ba556f430a int64 = 0
var jls_812dbeb0ffd2 int64 = 0
var jls_7e336e37ffe3 int64 = 0
var jls_3b78c0680ba8 int64 = 0
var jls_d57afa84b644 int64 = 0
var jls_f2bdbf2effda int64 = 0

