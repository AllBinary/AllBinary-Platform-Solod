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
// jpackage org.allbinary.data.tables.user
// jclass UserEntity extends AbSqlBean implements UserEntityInterface
// jfield UserEntity logUtil tableName COMMAND_SUCCESS_FOR_USER PASSWORD_LABEL EQUALS COMMAND_SUCCESS_BUT_LOGIN_FAILED INVALID_PASSWORD_LABEL NOT_EQUAL END_QUOTES
var UserEntity__sinit int64 = 0
func UserEntity__clinit() int64 {
	if (UserEntity__sinit != 0) {
		return 0
	}
	UserEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func UserEntity__initFields(this int64) int64 {
	UserEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_tableName(this, jr_literal(&jls_fb6d598c9cc9, "user"))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_COMMAND_SUCCESS_FOR_USER(this, jr_literal(&jls_9e50ca67a1c6, "Command Success for user: "))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_PASSWORD_LABEL(this, jr_literal(&jls_d95efa92e494, " Password: "))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_EQUALS(this, jr_literal(&jls_f50558ccd0d1, "=="))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_COMMAND_SUCCESS_BUT_LOGIN_FAILED(this, jr_literal(&jls_905699e89e3a, "Command Success but login failed for user: "))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_INVALID_PASSWORD_LABEL(this, jr_literal(&jls_df9d9a33d48b, " Password: \x0a\""))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_NOT_EQUAL(this, jr_literal(&jls_9ae8491f2668, "\"!=\""))
	if (jexc != 0) {
		return 0
	}
	UserEntity__uset_END_QUOTES(this, jgetf_QUOTE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	UserEntity__initFields(this)
	jm_setTableName_1__hS(this, UserEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEntity__new_0() int64 {
	UserEntity__clinit()
	var this int64 = jnew(jcid_UserEntity, jsize_UserEntity)
	_ = this
	UserEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	for {
		AbSqlBean__m_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOU(UserEntity__uget_logUtil(this), jgetf_SUCCESS(UserEntity__uget_commonStrings(this)), this, UserEntity__uget_INSERT(this))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOUU(UserEntity__uget_logUtil(this), jgetf_FAILURE(UserEntity__uget_commonStrings(this)), this, UserEntity__uget_INSERT(this), l_e)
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
func UserEntity__m_getAdministrators_0(this int64) int64 {
	return jm_getUsersWithRole_1__hU(this, jgetf_ADMINISTRATOR(UserRoleFactory__s_getInstance_0()))
	return 0
	return 0
}
func UserEntity__m_getStoreManagers_1__pO(this int64, p_storeFrontInterface int64) int64 {
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	var l_usersVector int64 = BasicArrayListD__new_0()
	_ = l_usersVector
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jm_toString_0(UserRoleData__sget_NAME()), jm_toString_0(jgetf_STOREMANAGER(UserRoleFactory__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, UserData__sget_PERMISSIONS(), jm_getName_0(l_storeFrontInterface))
	if (jexc != 0) {
		return 0
	}
	var l_usersHashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_keysAndValues)
	_ = l_usersHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_usersHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N79182 bool = true
		_ = jfirst_N79182
		for {
			if (!jfirst_N79182) {
				l_i = ji((l_i + 1))
			}
			jfirst_N79182 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_userHashMap int64 = jm_get_1__hI(l_usersHashMapVector, l_i)
			_ = l_userHashMap
			if (jexc != 0) {
				break
			}
			if jt(jb((l_userHashMap != 0))) {
				jm_add_1__hO(l_usersVector, User__new_1(l_userHashMap))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_usersVector
	return 0
	return 0
}
func UserEntity__m_getCustomers_0(this int64) int64 {
	return jm_getUsersWithRole_1__hU(this, jgetf_CUSTOMER(UserRoleFactory__s_getInstance_0()))
	return 0
	return 0
}
func UserEntity__m_getUsersWithRole_1__pO(this int64, p_userRole int64) int64 {
	var l_userRole int64 = p_userRole
	_ = l_userRole
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	var l_usersVector int64 = BasicArrayListD__new_0()
	_ = l_usersVector
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jm_toString_0(UserRoleData__sget_NAME()), jm_toString_0(l_userRole))
	if (jexc != 0) {
		return 0
	}
	var l_usersHashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_keysAndValues)
	_ = l_usersHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_usersHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N79792 bool = true
		_ = jfirst_N79792
		for {
			if (!jfirst_N79792) {
				l_index = ji((l_index + 1))
			}
			jfirst_N79792 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_userHashMap int64 = jm_get_1__hI(l_usersHashMapVector, l_index)
			_ = l_userHashMap
			if (jexc != 0) {
				break
			}
			if jt(jb((l_userHashMap != 0))) {
				jm_add_1__hO(l_usersVector, User__new_1(l_userHashMap))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_usersVector
	return 0
	return 0
}
func UserEntity__m_getUsers_1__pO(this int64, p_storeFrontInterface int64) int64 {
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	var l_usersVector int64 = BasicArrayListD__new_0()
	_ = l_usersVector
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), jm_getName_0(l_storeFrontInterface))
	if (jexc != 0) {
		return 0
	}
	var l_usersHashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_keysAndValues)
	_ = l_usersHashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_usersHashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N80319 bool = true
		_ = jfirst_N80319
		for {
			if (!jfirst_N80319) {
				l_index = ji((l_index + 1))
			}
			jfirst_N80319 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_userHashMap int64 = jm_get_1__hI(l_usersHashMapVector, l_index)
			_ = l_userHashMap
			if (jexc != 0) {
				break
			}
			if jt(jb((l_userHashMap != 0))) {
				jm_add_1__hO(l_usersVector, User__new_1(l_userHashMap))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_usersVector
	return 0
	return 0
}
func UserEntity__m_getUser_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_row int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_row
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_row, UserData__sget_USERNAME(), l_userName)
	if (jexc != 0) {
		return 0
	}
	var l_userHashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_row)
	_ = l_userHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_userHashMap != 0))) {
		return CreateUserFactory__s_getInstance_1__hO(l_userHashMap)
	} else {
		return 0
	}
	return 0
	return 0
}
func UserEntity__m_deleteWhere_2__pSS(this int64, p_key int64, p_value int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	for {
		AbSqlBean__m_deleteWhere_2__hSS(this, l_key, l_value)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserEntity__uget_logUtil(this), jgetf_SUCCESS(UserEntity__uget_commonStrings(this)), this, jr_literal(&jls_11d64ad47c2c, "deleteWhere"))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserEntity__uget_logUtil(this), jgetf_FAILURE(UserEntity__uget_commonStrings(this)), this, jr_literal(&jls_11d64ad47c2c, "deleteWhere"), l_e)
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
func UserEntity__m_login_2__pSS(this int64, p_userName int64, p_password int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_password int64 = p_password
	_ = l_password
	for {
		var l_isUserNameAndPasswordCorrect int64 = 0
		_ = l_isUserNameAndPasswordCorrect
		var l_result int64 = AbSqlBean__m_getField_3__hSSS(this, UserData__sget_USERNAME(), l_userName, UserData__sget_PASSWORD())
		_ = l_result
		if (jexc != 0) {
			break
		}
		var l_encryption int64 = AbSqlBean__m_getField_3__hSSS(this, UserData__sget_USERNAME(), l_userName, jgetf_ENCRYPTION(EntryData__s_getInstance_0()))
		_ = l_encryption
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((l_encryption != 0))) && jt(jb((jm_compareTo_1__hS(l_encryption, jgetf_EMPTY_STRING(UserEntity__uget_stringUtil(this))) != 0)))))) {
			l_isUserNameAndPasswordCorrect = jm_compareTo_1__hU(l_result, jm_encrypt_1__hS(SuperCrypt__new_1(jm_intValue_0(Integer__new_1(l_encryption))), l_password))
			if (jexc != 0) {
				break
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(UserEntity__uget_logUtil(this), jr_concat(jr_concat(jr_literal(&jls_905699e89e3a, "Command Success but login failed for user: "), l_userName), jr_literal(&jls_bdb46da7d5bf, " because user did not exist")), this, jr_literal(&jls_accb13fe23de, "login"))
				if (jexc != 0) {
					break
				}
			}
			return GLOBALS2__sget_LOGINFAILED()
		}
		if jt(jb((l_isUserNameAndPasswordCorrect == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_COMMAND_SUCCESS_FOR_USER(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_userName)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_PASSWORD_LABEL(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_password)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_EQUALS(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_result)
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(UserEntity__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_accb13fe23de, "login"))
				if (jexc != 0) {
					break
				}
			}
			return GLOBALS2__sget_LOGINSUCCESS()
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_COMMAND_SUCCESS_BUT_LOGIN_FAILED(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_userName)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_INVALID_PASSWORD_LABEL(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hU(l_stringBuffer, jm_encrypt_1__hS(SuperCrypt__new_1(jm_intValue_0(Integer__new_1(l_encryption))), l_password))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_NOT_EQUAL(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_result)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, UserEntity__uget_END_QUOTES(this))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(UserEntity__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_accb13fe23de, "login"))
				if (jexc != 0) {
					break
				}
			}
			return GLOBALS2__sget_LOGINFAILED()
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserEntity__uget_logUtil(this), jgetf_FAILURE(UserEntity__uget_commonStrings(this)), this, jr_literal(&jls_accb13fe23de, "login"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_679348fd6db8, "Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEntity__m_update_2__pSO(this int64, p_userName int64, p_updatedValues int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_updatedValues int64 = p_updatedValues
	_ = l_updatedValues
	AbSqlBean__m_updateWhere_3__hSSO(this, UserData__sget_USERNAME(), l_userName, l_updatedValues)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEntity__m_dropTables_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
func UserEntity__m_createTableStatement_0(this int64) int64 {
	var l_entryData int64 = EntryData__s_getInstance_0()
	_ = l_entryData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(UserEntity__uget_sqlStrings(this))), UserEntity__uget_tableName(this)), jgetf_START(UserEntity__uget_sqlStrings(this))), UserData__sget_USERNAME()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_PREFIXNAME()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_FIRSTNAME()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_LASTNAME()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_MIDDLENAME()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_SUFFIXNAME()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_COMPANY()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_POSITIONATCOMPANY()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_MAINEMAIL()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_SECONDARYEMAIL()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_HOMEPHONE()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_CELLPHONE()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_WORKPHONE()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_OTHERCONTACT()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_ELECTRONICDEVICE()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_FAX()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), jm_toString_0(UserRoleData__sget_NAME())), jgetf_MAX_CHAR_COLUMN_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_CONFIGURATION()), jgetf_BLOB_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_PERMISSIONS()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), jgetf_ENCRYPTION(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_SECRET()), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), UserData__sget_PASSWORD()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), jgetf_ENABLE(l_entryData)), jgetf_MAX_CHAR_COLUMN(UserEntity__uget_sqlTypeStrings(this))), jgetf_TIMECREATED(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), jgetf_LASTMODIFIED(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(UserEntity__uget_sqlTypeStrings(this))), jgetf_PRIMARY_KEY(UserEntity__uget_sqlStrings(this))), UserData__sget_USERNAME()), jgetf_END(UserEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func UserEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func UserEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
var jls_fb6d598c9cc9 int64 = 0
var jls_9e50ca67a1c6 int64 = 0
var jls_d95efa92e494 int64 = 0
var jls_f50558ccd0d1 int64 = 0
var jls_905699e89e3a int64 = 0
var jls_df9d9a33d48b int64 = 0
var jls_9ae8491f2668 int64 = 0
var jls_11d64ad47c2c int64 = 0
var jls_bdb46da7d5bf int64 = 0
var jls_accb13fe23de int64 = 0
var jls_679348fd6db8 int64 = 0

