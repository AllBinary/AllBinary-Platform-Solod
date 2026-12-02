//
// * 
// * To change this license header, choose License Headers in Project Properties. 
// * To change this template file, choose Tools | Templates 
// * and open the template in the editor.  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.communication.sql
// jclass AbDatabaseManagement extends AbSqlBean
// jfield AbDatabaseManagement logUtil commonStrings sqlCommandLog GRANT_ALL DOT_STAR TO AT_LOCALHOST IDENTIFIED_BY WITH_GRANT_OPTION FAILED GET_HOST_NAME METHOD_ADD_USER METHOD_ADD_USERS METHOD_ADD_DB METHOD_ADD_DATABASES METHOD_ADD_TABLES UNABLE_TO_CREATE_USER UNABLE_TO_CREATE_DATABASE UNABLE_TO_CREATE_TABLES ADD_TABLES_RESULTS_LABEL
var AbDatabaseManagement__sinit int64 = 0
func AbDatabaseManagement__clinit() int64 {
	if (AbDatabaseManagement__sinit != 0) {
		return 0
	}
	AbDatabaseManagement__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func AbDatabaseManagement__initFields(this int64) int64 {
	AbDatabaseManagement__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_sqlCommandLog(this, StringMaker__new_0())
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_GRANT_ALL(this, jr_literal(&jls_dcc41b41b8a1, "GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, INDEX, ALTER ON "))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_DOT_STAR(this, jr_literal(&jls_ee83a5de9076, ".*"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_TO(this, jr_literal(&jls_becf896cec97, " TO "))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_AT_LOCALHOST(this, jr_literal(&jls_b2442a2fbd81, "@localhost"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_IDENTIFIED_BY(this, jr_literal(&jls_49914cc0bc0e, " IDENTIFIED BY '"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_WITH_GRANT_OPTION(this, jr_literal(&jls_ba1e25f8fac6, "' WITH GRANT OPTION"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_FAILED(this, jr_literal(&jls_7cbd524d3e2f, "Failed"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_GET_HOST_NAME(this, jr_literal(&jls_411da1ef86dd, "getHostName()"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_METHOD_ADD_USER(this, jr_literal(&jls_8227c49023b6, "addUser()"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_METHOD_ADD_USERS(this, jr_literal(&jls_886c870662f1, "addUsers()"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_METHOD_ADD_DB(this, jr_literal(&jls_3b9749efdaad, "addDb()"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_METHOD_ADD_DATABASES(this, jr_literal(&jls_c7e05f7d1dc1, "addDatabases()"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_METHOD_ADD_TABLES(this, jr_literal(&jls_b5f534f5afcc, "addTables()"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_UNABLE_TO_CREATE_USER(this, jr_literal(&jls_9ae785e4775a, "Unable to Create User: "))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_UNABLE_TO_CREATE_DATABASE(this, jr_literal(&jls_acd8b9267c5d, "Unable to Create Database: "))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_UNABLE_TO_CREATE_TABLES(this, jr_literal(&jls_70fee2136801, "Unable to Create Tables"))
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__uset_ADD_TABLES_RESULTS_LABEL(this, jr_literal(&jls_4f6c87a4fd07, "Add Table Results: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbDatabaseManagement__init_1(this int64, p_databaseConnectionInfoInterface int64) int64 {
	var l_databaseConnectionInfoInterface int64 = p_databaseConnectionInfoInterface
	_ = l_databaseConnectionInfoInterface
	AbSqlBean__init_1(this, l_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__initFields(this)
	return 0
	return 0
}
func AbDatabaseManagement__new_1(p_databaseConnectionInfoInterface int64) int64 {
	AbDatabaseManagement__clinit()
	var this int64 = jnew(jcid_AbDatabaseManagement, jsize_AbDatabaseManagement)
	_ = this
	AbDatabaseManagement__init_1(this, p_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbDatabaseManagement__init_b_1(this int64, p_connectionInfo int64) int64 {
	var l_connectionInfo int64 = p_connectionInfo
	_ = l_connectionInfo
	AbSqlBean__init_1(this, l_connectionInfo)
	if (jexc != 0) {
		return 0
	}
	AbDatabaseManagement__initFields(this)
	return 0
	return 0
}
func AbDatabaseManagement__new_b_1(p_connectionInfo int64) int64 {
	AbDatabaseManagement__clinit()
	var this int64 = jnew(jcid_AbDatabaseManagement, jsize_AbDatabaseManagement)
	_ = this
	AbDatabaseManagement__init_b_1(this, p_connectionInfo)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbDatabaseManagement__m_getHostName_0(this int64) int64 {
	for {
		var l_addr int64 = InetAddress__s_getLocalHost_0()
		_ = l_addr
		if (jexc != 0) {
			break
		}
		return jm_getHostName_0(l_addr)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AbDatabaseManagement__uget_logUtil(this), AbDatabaseManagement__uget_FAILED(this), this, AbDatabaseManagement__uget_GET_HOST_NAME(this), l_e)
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
func AbDatabaseManagement__m_addDbUser_4__pSSSS(this int64, p_hostName int64, p_db int64, p_userName int64, p_password int64) int64 {
	var l_hostName int64 = p_hostName
	_ = l_hostName
	var l_db int64 = p_db
	_ = l_db
	var l_userName int64 = p_userName
	_ = l_userName
	var l_password int64 = p_password
	_ = l_password
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, AbDatabaseManagement__uget_GRANT_ALL(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_db)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, AbDatabaseManagement__uget_DOT_STAR(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, AbDatabaseManagement__uget_TO(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_userName)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_hostName)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, AbDatabaseManagement__uget_IDENTIFIED_BY(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_password)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, AbDatabaseManagement__uget_WITH_GRANT_OPTION(this))
	if (jexc != 0) {
		return 0
	}
	var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
	_ = l_sqlStatement
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AbDatabaseManagement__uget_sqlCommandLog(this), l_sqlStatement)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AbDatabaseManagement__uget_sqlCommandLog(this), jgetf_NEW_LINE(AbDatabaseManagement__uget_commonSeps(this)))
	if (jexc != 0) {
		return 0
	}
	AbSqlBean__m_executeSQLStatement_1__hS(this, l_sqlStatement)
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
func AbDatabaseManagement__m_addDbUser_3__pSSS(this int64, p_db int64, p_userName int64, p_password int64) int64 {
	var l_db int64 = p_db
	_ = l_db
	var l_userName int64 = p_userName
	_ = l_userName
	var l_password int64 = p_password
	_ = l_password
	for {
		jm_addDbUser_4__hSSSS(this, AbDatabaseManagement__uget_AT_LOCALHOST(this), l_db, l_userName, l_password)
		if (jexc != 0) {
			break
		}
		var l_hostName int64 = jm_getHostName_0(this)
		_ = l_hostName
		if (jexc != 0) {
			break
		}
		if jt(jb((l_hostName != 0))) {
			jm_addDbUser_4__hSSSS(this, l_hostName, l_db, l_userName, l_password)
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AbDatabaseManagement__uget_logUtil(this), jr_concat(AbDatabaseManagement__uget_UNABLE_TO_CREATE_USER(this), l_userName), this, AbDatabaseManagement__uget_METHOD_ADD_USER(this), l_e)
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
func AbDatabaseManagement__m_addDb_1__pS(this int64, p_db int64) int64 {
	var l_db int64 = p_db
	_ = l_db
	for {
		var l_sqlStatement int64 = jr_concat(jgetf_CREATE_DATABASE(AbDatabaseManagement__uget_sqlStrings(this)), l_db)
		_ = l_sqlStatement
		jm_append_1__hS(AbDatabaseManagement__uget_sqlCommandLog(this), l_sqlStatement)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(AbDatabaseManagement__uget_sqlCommandLog(this), jgetf_NEW_LINE(AbDatabaseManagement__uget_commonSeps(this)))
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_executeSQLStatement_1__hS(this, l_sqlStatement)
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
		jm_put_4__hSOSU(AbDatabaseManagement__uget_logUtil(this), jr_concat(AbDatabaseManagement__uget_UNABLE_TO_CREATE_DATABASE(this), l_db), this, AbDatabaseManagement__uget_METHOD_ADD_DB(this), l_e)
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
var jls_dcc41b41b8a1 int64 = 0
var jls_ee83a5de9076 int64 = 0
var jls_becf896cec97 int64 = 0
var jls_b2442a2fbd81 int64 = 0
var jls_49914cc0bc0e int64 = 0
var jls_ba1e25f8fac6 int64 = 0
var jls_7cbd524d3e2f int64 = 0
var jls_411da1ef86dd int64 = 0
var jls_8227c49023b6 int64 = 0
var jls_886c870662f1 int64 = 0
var jls_3b9749efdaad int64 = 0
var jls_c7e05f7d1dc1 int64 = 0
var jls_b5f534f5afcc int64 = 0
var jls_9ae785e4775a int64 = 0
var jls_acd8b9267c5d int64 = 0
var jls_70fee2136801 int64 = 0
var jls_4f6c87a4fd07 int64 = 0

