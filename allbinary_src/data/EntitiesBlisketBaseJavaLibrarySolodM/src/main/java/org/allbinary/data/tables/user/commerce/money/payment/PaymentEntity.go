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
// jpackage org.allbinary.data.tables.user.commerce.money.payment
// jclass PaymentEntity extends AbSqlBean implements PaymentEntityInterface
// jfield PaymentEntity logUtil tableName
var PaymentEntity__sinit int64 = 0
func PaymentEntity__clinit() int64 {
	if (PaymentEntity__sinit != 0) {
		return 0
	}
	PaymentEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func PaymentEntity__initFields(this int64) int64 {
	PaymentEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PaymentEntity__uset_tableName(this, jr_literal(&jls_0f636cb3633d, "payment"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	PaymentEntity__initFields(this)
	jm_setTableName_1__hS(this, PaymentEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentEntity__new_0() int64 {
	PaymentEntity__clinit()
	var this int64 = jnew(jcid_PaymentEntity, jsize_PaymentEntity)
	_ = this
	PaymentEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentEntity__m_getLastId_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	return AbSqlBean__m_getLargestIntegerInColumnWhere_3__hSSS(this, PaymentData__sget_ID(), UserData__sget_USERNAME(), l_userName)
	return 0
	return 0
}
func PaymentEntity__m_setDefault_2__pSO(this int64, p_userName int64, p_index int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_index int64 = p_index
	_ = l_index
	for {
		var l_updateKeyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_updateKeyAndValue
		if (jexc != 0) {
			break
		}
		var l_whereKeyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_whereKeyAndValue
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereKeyAndValue, UserData__sget_USERNAME(), l_userName)
		if (jexc != 0) {
			break
		}
		var l_paymentInterface int64 = jm_getDefault_1__hS(this, l_userName)
		_ = l_paymentInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((l_paymentInterface != 0))) {
			jm_put_2__hSS(l_updateKeyAndValue, jgetf_DEFAULT(EntryData__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(l_whereKeyAndValue, PaymentData__sget_ID(), jm_getId_0(l_paymentInterface))
			if (jexc != 0) {
				break
			}
			AbSqlBean__m_updateWhere_2__hOO(this, l_whereKeyAndValue, l_updateKeyAndValue)
			if (jexc != 0) {
				break
			}
		}
		jm_put_2__hSS(l_updateKeyAndValue, jgetf_DEFAULT(EntryData__s_getInstance_0()), jgetf_DEFAULT(EntryData__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereKeyAndValue, PaymentData__sget_ID(), jm_toString_0(l_index))
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_updateWhere_2__hOO(this, l_whereKeyAndValue, l_updateKeyAndValue)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_c69910f8b8f6, "setDefault"))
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
			jm_put_4__hSOSU(PaymentEntity__uget_logUtil(this), jgetf_FAILURE(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_c69910f8b8f6, "setDefault"), l_e)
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
func PaymentEntity__m_get_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	for {
		var l_paymentVector int64 = BasicArrayListD__new_0()
		_ = l_paymentVector
		if (jexc != 0) {
			break
		}
		var l_keyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keyAndValue
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keyAndValue, UserData__sget_USERNAME(), l_userName)
		if (jexc != 0) {
			break
		}
		var l_paymentList int64 = AbSqlBean__m_getRows_1__hO(this, l_keyAndValue)
		_ = l_paymentList
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_paymentList)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N76910 bool = true
			_ = jfirst_N76910
			for {
				if (!jfirst_N76910) {
					l_index = ji((l_index + 1))
				}
				jfirst_N76910 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_paymentHashMap int64 = jm_get_1__hI(l_paymentList, l_index)
				_ = l_paymentHashMap
				if (jexc != 0) {
					break
				}
				var l_payment int64 = Payment__new_1(l_paymentHashMap)
				_ = l_payment
				if (jexc != 0) {
					break
				}
				if jt(jb((l_payment != 0))) {
					jm_add_1__hO(l_paymentVector, l_payment)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_paymentVector
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentEntity__uget_logUtil(this), jgetf_FAILURE(PaymentEntity__uget_commonStrings(this)), this, jgetf_GET(PaymentEntity__uget_commonStrings(this)), l_e)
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
func PaymentEntity__m_getDefault_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	for {
		var l_paymentHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_paymentHashMap
		if (jexc != 0) {
			break
		}
		var l_updateKeyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_updateKeyAndValue
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_updateKeyAndValue, jgetf_DEFAULT(EntryData__s_getInstance_0()), jgetf_DEFAULT(EntryData__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_updateKeyAndValue, UserData__sget_USERNAME(), l_userName)
		if (jexc != 0) {
			break
		}
		l_paymentHashMap = AbSqlBean__m_getRow_1__hO(this, l_updateKeyAndValue)
		if (jexc != 0) {
			break
		}
		if jt(jb((l_paymentHashMap != 0))) {
			var l_payment int64 = Payment__new_1(l_paymentHashMap)
			_ = l_payment
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(PaymentEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_ca17f7b612fd, "getDefault"))
				if (jexc != 0) {
					break
				}
			}
			return l_payment
		} else {
			return 0
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentEntity__uget_logUtil(this), jgetf_FAILURE(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_ca17f7b612fd, "getDefault"), l_e)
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
func PaymentEntity__m_remove_2__pSO(this int64, p_userName int64, p_index int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_index int64 = p_index
	_ = l_index
	for {
		var l_whereHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_whereHashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereHashMap, UserData__sget_USERNAME(), l_userName)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSO(l_whereHashMap, PaymentData__sget_ID(), jm_toString_0(l_index))
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_deleteWhere_1__hO(this, l_whereHashMap)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_9a2dd32a509a, "remove"))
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
			jm_put_4__hSOSU(PaymentEntity__uget_logUtil(this), jgetf_FAILURE(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_9a2dd32a509a, "remove"), l_e)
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
func PaymentEntity__m_add_2__pSO(this int64, p_userName int64, p_paymentInterface int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_paymentInterface int64 = p_paymentInterface
	_ = l_paymentInterface
	for {
		var l_vector int64 = BasicArrayListD__new_0()
		_ = l_vector
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getNext_0(PaymentIdGenerator__new_0()))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, l_userName)
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getName_0(l_paymentInterface))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getType_0(l_paymentInterface))
		if (jexc != 0) {
			break
		}
		jm_add_1__hU(l_vector, jm_getExpiration_0(l_paymentInterface))
		if (jexc != 0) {
			break
		}
		var l_random int64 = jm_nextInt_1__hI(Random__new_0(), SuperCrypt__sget_KEYMAX())
		_ = l_random
		if (jexc != 0) {
			break
		}
		jm_add_1__hU(l_vector, jm_encrypt_1__hS(SuperCrypt__new_1(l_random), jm_getNumber_0(l_paymentInterface)))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_toString_0(Integer__new_1(l_random)))
		if (jexc != 0) {
			break
		}
		var l_calendar int64 = Calendar__s_getInstance_0()
		_ = l_calendar
		if (jexc != 0) {
			break
		}
		var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
		_ = l_time
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, l_time)
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_insert_1__hO(this, l_vector)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_0ec62ae6e073, "add"))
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
			jm_put_4__hSOSU(PaymentEntity__uget_logUtil(this), jgetf_FAILURE(PaymentEntity__uget_commonStrings(this)), this, jr_literal(&jls_0ec62ae6e073, "add"), l_e)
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
func PaymentEntity__m_createTableStatement_0(this int64) int64 {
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
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(PaymentEntity__uget_sqlStrings(this))), PaymentEntity__uget_tableName(this)), jgetf_START(PaymentEntity__uget_sqlStrings(this))), PaymentData__sget_ID()), jgetf_MAX_BIG_INT_UNSIGNED_AUTO_INCREMENT_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), UserData__sget_USERNAME()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), jgetf_DEFAULT(l_entryData)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), PaymentData__sget_NAME()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), PaymentData__sget_TYPE()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), PaymentData__sget_EXPIRATION()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), PaymentData__sget_NUMBER()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), jgetf_ENCRYPTION(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), jgetf_TIMECREATED(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(PaymentEntity__uget_sqlTypeStrings(this))), jgetf_PRIMARY_KEY(PaymentEntity__uget_sqlStrings(this))), PaymentData__sget_ID()), jgetf_END(PaymentEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func PaymentEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func PaymentEntity__m_drop_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
func PaymentEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	AbSqlBean__m_insert_1__hO(this, l_values)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
var jls_0f636cb3633d int64 = 0
var jls_c69910f8b8f6 int64 = 0
var jls_ca17f7b612fd int64 = 0
var jls_9a2dd32a509a int64 = 0
var jls_0ec62ae6e073 int64 = 0

