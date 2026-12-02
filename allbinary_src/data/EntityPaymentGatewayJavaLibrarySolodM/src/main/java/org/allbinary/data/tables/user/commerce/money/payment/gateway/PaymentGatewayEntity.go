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
// jpackage org.allbinary.data.tables.user.commerce.money.payment.gateway
// jclass PaymentGatewayEntity extends AbSqlBean implements PaymentGatewayEntityInterface
// jfield PaymentGatewayEntity logUtil tableName
var PaymentGatewayEntity__sinit int64 = 0
func PaymentGatewayEntity__clinit() int64 {
	if (PaymentGatewayEntity__sinit != 0) {
		return 0
	}
	PaymentGatewayEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func PaymentGatewayEntity__initFields(this int64) int64 {
	PaymentGatewayEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayEntity__uset_tableName(this, jr_literal(&jls_7ead199ae486, "paymentgateways"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayEntity__initFields(this)
	jm_setTableName_1__hS(this, PaymentGatewayEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_CONSTRUCTOR(PaymentGatewayEntity__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(PaymentGatewayEntity__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func PaymentGatewayEntity__new_0() int64 {
	PaymentGatewayEntity__clinit()
	var this int64 = jnew(jcid_PaymentGatewayEntity, jsize_PaymentGatewayEntity)
	_ = this
	PaymentGatewayEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayEntity__m_add_1__pO(this int64, p_paymentGatewayInterface int64) int64 {
	var l_paymentGatewayInterface int64 = p_paymentGatewayInterface
	_ = l_paymentGatewayInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_START(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_0ec62ae6e073, "add"))
			if (jexc != 0) {
				break
			}
		}
		var l_vector int64 = BasicArrayListD__new_0()
		_ = l_vector
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_vector, jm_getNext_0(PaymentGatewayIdGenerator__new_0()))
		if (jexc != 0) {
			break
		}
		jm_addAllList_1__hU(l_vector, jm_toVector_0(PaymentGatewayEncryptedMapping__new_1(l_paymentGatewayInterface)))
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
		jm_add_1__hS(l_vector, l_time)
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_insert_1__hO(this, l_vector)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_END(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_0ec62ae6e073, "add"))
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
			jm_put_4__hSOSU(PaymentGatewayEntity__uget_logUtil(this), jgetf_FAILURE(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_0ec62ae6e073, "add"), l_e)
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
func PaymentGatewayEntity__m_update_1__pO(this int64, p_paymentGatewayInterface int64) int64 {
	var l_paymentGatewayInterface int64 = p_paymentGatewayInterface
	_ = l_paymentGatewayInterface
	for {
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
		jm_setLastModified_1__hS(l_paymentGatewayInterface, l_time)
		if (jexc != 0) {
			break
		}
		var l_whereKeyValuePairs int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_whereKeyValuePairs
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereKeyValuePairs, jm_toString_0(jgetf_NAME(StoreFrontData__s_getInstance_0())), jm_getStoreName_0(l_paymentGatewayInterface))
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereKeyValuePairs, jm_toString_0(PaymentGatewayData__sget_NAME()), jm_getName_0(l_paymentGatewayInterface))
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_get_1__hS(l_whereKeyValuePairs, jgetf_TIMECREATED(EntryData__s_getInstance_0())) != 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_924e870373d7, "Don't update TimeCreated for update")))
			if (jexc != 0) {
				break
			}
		}
		var l_updateHashMap int64 = jm_toHashMap_0(PaymentGatewayEncryptedMapping__new_1(l_paymentGatewayInterface))
		_ = l_updateHashMap
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_updateWhere_2__hOO(this, l_whereKeyValuePairs, l_updateHashMap)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_d6b2337271d4, "update"))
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
			jm_put_4__hSOSU(PaymentGatewayEntity__uget_logUtil(this), jgetf_FAILURE(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_d6b2337271d4, "update"), l_e)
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
func PaymentGatewayEntity__m_getPaymentGatewayInterface_2__pSO(this int64, p_storeName int64, p_paymentType int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	for {
		var l_paymentGatewayHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_paymentGatewayHashMap
		if (jexc != 0) {
			break
		}
		var l_whereKeyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_whereKeyAndValue
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereKeyAndValue, jm_toString_0(jgetf_NAME(StoreFrontData__s_getInstance_0())), l_storeName)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereKeyAndValue, jm_toString_0(PaymentGatewayData__sget_NAME()), jm_getName_0(l_paymentType))
		if (jexc != 0) {
			break
		}
		l_paymentGatewayHashMap = AbSqlBean__m_getRow_1__hO(this, l_whereKeyAndValue)
		if (jexc != 0) {
			break
		}
		if jt(jb((l_paymentGatewayHashMap != 0))) {
			var l_userName int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(UserData__sget_USERNAME()))
			_ = l_userName
			if (jexc != 0) {
				break
			}
			var l_password int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(UserData__sget_PASSWORD()))
			_ = l_password
			if (jexc != 0) {
				break
			}
			var l_special1 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL1()))
			_ = l_special1
			if (jexc != 0) {
				break
			}
			var l_special2 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL2()))
			_ = l_special2
			if (jexc != 0) {
				break
			}
			var l_special3 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL3()))
			_ = l_special3
			if (jexc != 0) {
				break
			}
			var l_special4 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL4()))
			_ = l_special4
			if (jexc != 0) {
				break
			}
			var l_special5 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL5()))
			_ = l_special5
			if (jexc != 0) {
				break
			}
			var l_special6 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL6()))
			_ = l_special6
			if (jexc != 0) {
				break
			}
			var l_special7 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL7()))
			_ = l_special7
			if (jexc != 0) {
				break
			}
			var l_special8 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL8()))
			_ = l_special8
			if (jexc != 0) {
				break
			}
			var l_special9 int64 = jm_get_1__hS(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL9()))
			_ = l_special9
			if (jexc != 0) {
				break
			}
			var l_superCrypt int64 = SuperCrypt__new_1(PaymentGatewayData__sget_CRYPTNUM())
			_ = l_superCrypt
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(UserData__sget_USERNAME()), jm_decrypt_1__hS(l_superCrypt, l_userName))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(UserData__sget_PASSWORD()), jm_decrypt_1__hS(l_superCrypt, l_password))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL1()), jm_decrypt_1__hS(l_superCrypt, l_special1))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL2()), jm_decrypt_1__hS(l_superCrypt, l_special2))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL3()), jm_decrypt_1__hS(l_superCrypt, l_special3))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL4()), jm_decrypt_1__hS(l_superCrypt, l_special4))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL5()), jm_decrypt_1__hS(l_superCrypt, l_special5))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL6()), jm_decrypt_1__hS(l_superCrypt, l_special6))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL7()), jm_decrypt_1__hS(l_superCrypt, l_special7))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL8()), jm_decrypt_1__hS(l_superCrypt, l_special8))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSU(l_paymentGatewayHashMap, jm_toString_0(PaymentGatewayData__sget_SPECIAL9()), jm_decrypt_1__hS(l_superCrypt, l_special9))
			if (jexc != 0) {
				break
			}
			var l_paymentGatewayInterface int64 = jm_getInstance_1__hO(PaymentGatewayInterfaceFactory__new_0(), l_paymentGatewayHashMap)
			_ = l_paymentGatewayInterface
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_d8681ae8080b, "getPaymentGatewayInterface()"))
				if (jexc != 0) {
					break
				}
			}
			return l_paymentGatewayInterface
		} else {
			return jm_getInstance_1__hO(PaymentGatewayInterfaceFactory__new_0(), l_paymentType)
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayEntity__uget_logUtil(this), jr_concat(jr_literal(&jls_02dd8c16a426, "Command Failed for paymentType: "), jm_getName_0(l_paymentType)), this, jr_literal(&jls_432b6be31d03, "getPaymentGatewayInterface"), l_e)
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
func PaymentGatewayEntity__m_findPaymentTypeVectorByStore_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	for {
		var l_paymentGatewayNameVector int64 = BasicArrayListD__new_0()
		_ = l_paymentGatewayNameVector
		if (jexc != 0) {
			break
		}
		l_paymentGatewayNameVector = AbSqlBean__m_getColumnWhere_3__hSSS(this, jm_toString_0(PaymentGatewayData__sget_NAME()), jm_toString_0(jgetf_NAME(StoreFrontData__s_getInstance_0())), l_storeName)
		if (jexc != 0) {
			break
		}
		if jt(jb((l_paymentGatewayNameVector != 0))) {
			var l_paymentGatewayVector int64 = BasicArrayListD__new_0()
			_ = l_paymentGatewayVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_paymentGatewayNameVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_i int64 = 0
				_ = l_i
				var jfirst_N80618 bool = true
				_ = jfirst_N80618
				for {
					if (!jfirst_N80618) {
						l_i = ji((l_i + 1))
					}
					jfirst_N80618 = false
					if (!jt(jb((l_i < l_size)))) {
						break
					}
					var l_paymentTypeString int64 = jm_get_1__hI(l_paymentGatewayNameVector, l_i)
					_ = l_paymentTypeString
					if (jexc != 0) {
						break
					}
					var l_paymentType int64 = jm_get_1__hS(BasicPaymentTypeUtil__s_getInstance_0(), l_paymentTypeString)
					_ = l_paymentType
					if (jexc != 0) {
						break
					}
					jm_add_1__hO(l_paymentGatewayVector, l_paymentType)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_5bdd363600ec, "findPaymentTypeVectorByStore()"))
				if (jexc != 0) {
					break
				}
			}
			return l_paymentGatewayVector
		} else {
			return BasicArrayListD__new_0()
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayEntity__uget_logUtil(this), jgetf_FAILURE(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_c11a3a8eddb4, "findPaymentTypeVectorByStore"), l_e)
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
func PaymentGatewayEntity__m_remove_2__pSO(this int64, p_storeName int64, p_paymentType int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	for {
		var l_whereHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_whereHashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereHashMap, jm_toString_0(jgetf_NAME(StoreFrontData__s_getInstance_0())), l_storeName)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_whereHashMap, jm_toString_0(PaymentGatewayData__sget_NAME()), jm_getName_0(l_paymentType))
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_deleteWhere_1__hO(this, l_whereHashMap)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayEntity__uget_logUtil(this), jgetf_SUCCESS(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_9a2dd32a509a, "remove"))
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
			jm_put_4__hSOSU(PaymentGatewayEntity__uget_logUtil(this), jgetf_FAILURE(PaymentGatewayEntity__uget_commonStrings(this)), this, jr_literal(&jls_9a2dd32a509a, "remove"), l_e)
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
func PaymentGatewayEntity__m_createTableStatement_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(PaymentGatewayEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_START(PaymentGatewayEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_ID()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_AUTO_INCREMENT_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_ENABLE(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_NAME()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentData__sget_METHOD())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_MODE()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_TESTPROTOCOL()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_TESTSERVER()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_TESTPORT()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_TESTPATH()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SERVERPROTOCOL()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SERVER()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SERVERPORT()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SERVERPATH()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, UserData__sget_USERNAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, UserData__sget_PASSWORD())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_TIMEOUT()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYPROTOCOL()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYSERVER()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYPORT()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYPATH()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYUSERNAME()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYPASSWORD()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_PROXYTIMEOUT()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL1()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL2()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL3()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL4()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL5()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL6()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL7()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL8()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_SPECIAL9()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TIMECREATED(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(PaymentGatewayEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_PRIMARY_KEY(PaymentGatewayEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(PaymentGatewayData__sget_ID()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_END(PaymentGatewayEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func PaymentGatewayEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func PaymentGatewayEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
var jls_7ead199ae486 int64 = 0
var jls_0ec62ae6e073 int64 = 0
var jls_924e870373d7 int64 = 0
var jls_d6b2337271d4 int64 = 0
var jls_d8681ae8080b int64 = 0
var jls_02dd8c16a426 int64 = 0
var jls_432b6be31d03 int64 = 0
var jls_5bdd363600ec int64 = 0
var jls_c11a3a8eddb4 int64 = 0
var jls_9a2dd32a509a int64 = 0

