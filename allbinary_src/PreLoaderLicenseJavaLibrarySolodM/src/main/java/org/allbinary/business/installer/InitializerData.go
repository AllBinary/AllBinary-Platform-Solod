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
// jclass InitializerData extends Object
// jfield InitializerData DBUSER DBPASSWORD ADMINJDBCDRIVER ADMINSCHEMA ADMINSERVER ADMINPORT CUSTOMERJDBCDRIVER CUSTOMERNAME CUSTOMERUSERNAME CUSTOMERPASSWORD CUSTOMERSCHEMA CUSTOMERSERVER CUSTOMERPORT HISTORYJDBCDRIVER HISTORYNAME HISTORYUSERNAME HISTORYPASSWORD HISTORYSCHEMA HISTORYSERVER HISTORYPORT LOGJDBCDRIVER LOGNAME LOGUSERNAME LOGPASSWORD LOGSCHEMA LOGSERVER LOGPORT INVENTORYJDBCDRIVER INVENTORYNAME INVENTORYUSERNAME INVENTORYPASSWORD INVENTORYSCHEMA INVENTORYSERVER INVENTORYPORT STATICPAGESJDBCDRIVER STATICPAGESNAME STATICPAGESUSERNAME STATICPAGESPASSWORD STATICPAGESSCHEMA STATICPAGESSERVER STATICPAGESPORT
var InitializerData__sinit int64 = 0
var InitializerData__sv_instance int64 = 0
func InitializerData__sget_instance() int64 {
	InitializerData__clinit()
	return InitializerData__sv_instance
	return 0
}
func InitializerData__sset_instance(v int64) int64 {
	InitializerData__clinit()
	InitializerData__sv_instance = v
	return v
	return 0
}
func InitializerData__clinit() int64 {
	if (InitializerData__sinit != 0) {
		return 0
	}
	InitializerData__sinit = 1
	Object__clinit()
	InitializerData__sv_instance = InitializerData__new_0()
	return 0
	return 0
}
func InitializerData__initFields(this int64) int64 {
	InitializerData__uset_DBUSER(this, jr_literal(&jls_a7f4d42f8db1, "DBUSER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_DBPASSWORD(this, jr_literal(&jls_07d8bd3ab447, "DBPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_ADMINJDBCDRIVER(this, jr_literal(&jls_24a84352c3ed, "ADMIN_JDBCDRIVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_ADMINSCHEMA(this, jr_literal(&jls_9ecca8f5814a, "ADMINSCHEMA"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_ADMINSERVER(this, jr_literal(&jls_0ae807084329, "ADMINSERVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_ADMINPORT(this, jr_literal(&jls_0fd631f2b563, "ADMINPORT"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERJDBCDRIVER(this, jr_literal(&jls_22cdc8e81365, "CUSTOMER_JDBCDRIVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERNAME(this, jr_literal(&jls_951f2e44c239, "CUSTOMERNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERUSERNAME(this, jr_literal(&jls_e48090e107a0, "CUSTOMERUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERPASSWORD(this, jr_literal(&jls_dfe38d8843d7, "CUSTOMERPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERSCHEMA(this, jr_literal(&jls_f0735499864d, "CUSTOMERSCHEMA"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERSERVER(this, jr_literal(&jls_7d58a939040b, "CUSTOMERSERVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_CUSTOMERPORT(this, jr_literal(&jls_5910c5b134d1, "CUSTOMERPORT"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYJDBCDRIVER(this, jr_literal(&jls_ed94530c9b15, "HISTORY_JDBCDRIVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYNAME(this, jr_literal(&jls_866efc94528e, "HISTORYNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYUSERNAME(this, jr_literal(&jls_c70db21e6031, "HISTORYUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYPASSWORD(this, jr_literal(&jls_9714cc1f0718, "HISTORYPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYSCHEMA(this, jr_literal(&jls_47df7023e2eb, "HISTORYSCHEMA"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYSERVER(this, jr_literal(&jls_da5b770438ca, "HISTORYSERVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_HISTORYPORT(this, jr_literal(&jls_905e127948f9, "HISTORYPORT"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGJDBCDRIVER(this, jr_literal(&jls_711962a071b2, "LOG_JDBCDRIVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGNAME(this, jr_literal(&jls_94de3ffff67d, "LOGNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGUSERNAME(this, jr_literal(&jls_0428c646ede0, "LOGUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGPASSWORD(this, jr_literal(&jls_aa5dd6cccc0f, "LOGPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGSCHEMA(this, jr_literal(&jls_d35cd6b426bd, "LOGSCHEMA"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGSERVER(this, jr_literal(&jls_be50d39071b0, "LOGSERVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_LOGPORT(this, jr_literal(&jls_31b1f3d811cc, "LOGPORT"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYJDBCDRIVER(this, jr_literal(&jls_9f24b885ccfd, "INVENTORY_JDBCDRIVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYNAME(this, jr_literal(&jls_ba4afe42d086, "INVENTORYNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYUSERNAME(this, jr_literal(&jls_e65f875f497a, "INVENTORYUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYPASSWORD(this, jr_literal(&jls_5cc4dd70b8fd, "INVENTORYPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYSCHEMA(this, jr_literal(&jls_8dff62d94a55, "INVENTORYSCHEMA"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYSERVER(this, jr_literal(&jls_e88482798dd7, "INVENTORYSERVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_INVENTORYPORT(this, jr_literal(&jls_e8ffb122c980, "INVENTORYPORT"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESJDBCDRIVER(this, jr_literal(&jls_4a1da0378242, "STATICPAGES_JDBCDRIVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESNAME(this, jr_literal(&jls_5af588c1a31d, "STATICPAGESNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESUSERNAME(this, jr_literal(&jls_7301c39ce5c1, "STATICPAGESUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESPASSWORD(this, jr_literal(&jls_d44a3bac26bd, "STATICPAGESPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESSCHEMA(this, jr_literal(&jls_5b1d0fc53a11, "STATICPAGESSCHEMA"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESSERVER(this, jr_literal(&jls_870bc9e4e08b, "STATICPAGESSERVER"))
	if (jexc != 0) {
		return 0
	}
	InitializerData__uset_STATICPAGESPORT(this, jr_literal(&jls_a5ea16983e34, "STATICPAGESPORT"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitializerData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InitializerData__initFields(this)
	return 0
}
func InitializerData__new_0() int64 {
	InitializerData__clinit()
	var this int64 = jnew(jcid_InitializerData, jsize_InitializerData)
	_ = this
	InitializerData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitializerData__s_getInstance_0() int64 {
	InitializerData__clinit()
	return InitializerData__sget_instance()
	return 0
	return 0
}
func InitializerData__m_getJdbcDriverSolutionInfo_0(this int64) int64 {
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
var jls_a7f4d42f8db1 int64 = 0
var jls_07d8bd3ab447 int64 = 0
var jls_24a84352c3ed int64 = 0
var jls_9ecca8f5814a int64 = 0
var jls_0ae807084329 int64 = 0
var jls_0fd631f2b563 int64 = 0
var jls_22cdc8e81365 int64 = 0
var jls_951f2e44c239 int64 = 0
var jls_e48090e107a0 int64 = 0
var jls_dfe38d8843d7 int64 = 0
var jls_f0735499864d int64 = 0
var jls_7d58a939040b int64 = 0
var jls_5910c5b134d1 int64 = 0
var jls_ed94530c9b15 int64 = 0
var jls_866efc94528e int64 = 0
var jls_c70db21e6031 int64 = 0
var jls_9714cc1f0718 int64 = 0
var jls_47df7023e2eb int64 = 0
var jls_da5b770438ca int64 = 0
var jls_905e127948f9 int64 = 0
var jls_711962a071b2 int64 = 0
var jls_94de3ffff67d int64 = 0
var jls_0428c646ede0 int64 = 0
var jls_aa5dd6cccc0f int64 = 0
var jls_d35cd6b426bd int64 = 0
var jls_be50d39071b0 int64 = 0
var jls_31b1f3d811cc int64 = 0
var jls_9f24b885ccfd int64 = 0
var jls_ba4afe42d086 int64 = 0
var jls_e65f875f497a int64 = 0
var jls_5cc4dd70b8fd int64 = 0
var jls_8dff62d94a55 int64 = 0
var jls_e88482798dd7 int64 = 0
var jls_e8ffb122c980 int64 = 0
var jls_4a1da0378242 int64 = 0
var jls_5af588c1a31d int64 = 0
var jls_7301c39ce5c1 int64 = 0
var jls_d44a3bac26bd int64 = 0
var jls_5b1d0fc53a11 int64 = 0
var jls_870bc9e4e08b int64 = 0
var jls_a5ea16983e34 int64 = 0
var jls_ffe35bcc80b1 int64 = 0
var jls_d56b61ec1dd4 int64 = 0
var jls_4b9c84fc4565 int64 = 0
var jls_e646a011197f int64 = 0
var jls_3b3e00c38dce int64 = 0
var jls_de397b6dd397 int64 = 0
var jls_e20ddd3cb93e int64 = 0
var jls_c7affea32187 int64 = 0
var jls_c84dcbdcd97a int64 = 0

