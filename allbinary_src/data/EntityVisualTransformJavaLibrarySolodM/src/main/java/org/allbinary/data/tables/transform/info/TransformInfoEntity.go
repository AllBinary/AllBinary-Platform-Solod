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
// jpackage org.allbinary.data.tables.transform.info
// jclass TransformInfoEntity extends AbSqlBean implements TransformInfoEntityInterface
// jfield TransformInfoEntity logUtil tableName abeClientInformation transformInfoFactoryInterface transformInfoObjectConfigAndManipulatorFactoryInterface transformInfoObjectConfigGeneratorFactoryInterface
var TransformInfoEntity__sinit int64 = 0
func TransformInfoEntity__clinit() int64 {
	if (TransformInfoEntity__sinit != 0) {
		return 0
	}
	TransformInfoEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func TransformInfoEntity__initFields(this int64) int64 {
	TransformInfoEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformInfoEntity__uset_tableName(this, jr_literal(&jls_1b845dc4912b, "transforminfo"))
	if (jexc != 0) {
		return 0
	}
	TransformInfoEntity__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoEntity__init_3(this int64, p_transformInfoObjectConfigGeneratorFactoryInterface int64, p_transformInfoObjectConfigAndManipulatorFactoryInterface int64, p_transformInfoFactoryInterface int64) int64 {
	var l_transformInfoObjectConfigGeneratorFactoryInterface int64 = p_transformInfoObjectConfigGeneratorFactoryInterface
	_ = l_transformInfoObjectConfigGeneratorFactoryInterface
	var l_transformInfoObjectConfigAndManipulatorFactoryInterface int64 = p_transformInfoObjectConfigAndManipulatorFactoryInterface
	_ = l_transformInfoObjectConfigAndManipulatorFactoryInterface
	var l_transformInfoFactoryInterface int64 = p_transformInfoFactoryInterface
	_ = l_transformInfoFactoryInterface
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	TransformInfoEntity__initFields(this)
	jm_setTableName_1__hS(this, TransformInfoEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	TransformInfoEntity__uset_transformInfoObjectConfigGeneratorFactoryInterface(this, l_transformInfoObjectConfigGeneratorFactoryInterface)
	TransformInfoEntity__uset_transformInfoObjectConfigAndManipulatorFactoryInterface(this, l_transformInfoObjectConfigAndManipulatorFactoryInterface)
	TransformInfoEntity__uset_transformInfoFactoryInterface(this, l_transformInfoFactoryInterface)
	return 0
	return 0
}
func TransformInfoEntity__new_3(p_transformInfoObjectConfigGeneratorFactoryInterface int64, p_transformInfoObjectConfigAndManipulatorFactoryInterface int64, p_transformInfoFactoryInterface int64) int64 {
	TransformInfoEntity__clinit()
	var this int64 = jnew(jcid_TransformInfoEntity, jsize_TransformInfoEntity)
	_ = this
	TransformInfoEntity__init_3(this, p_transformInfoObjectConfigGeneratorFactoryInterface, p_transformInfoObjectConfigAndManipulatorFactoryInterface, p_transformInfoFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	for {
		AbSqlBean__m_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOU(TransformInfoEntity__uget_logUtil(this), jgetf_SUCCESS(TransformInfoEntity__uget_commonStrings(this)), this, TransformInfoEntity__uget_INSERT(this))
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
			jm_put_4__hSOUU(TransformInfoEntity__uget_logUtil(this), jgetf_FAILURE(TransformInfoEntity__uget_commonStrings(this)), this, TransformInfoEntity__uget_INSERT(this), l_e)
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
func TransformInfoEntity__m_delete_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	for {
		AbSqlBean__m_deleteWhere_2__hSS(this, jgetf_NAME(TransformInfoData__s_getInstance_0()), l_value)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoEntity__uget_logUtil(this), jgetf_SUCCESS(TransformInfoEntity__uget_commonStrings(this)), this, jgetf_delete(TransformInfoEntity__uget_commonStrings(this)))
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
			jm_put_4__hSOSU(TransformInfoEntity__uget_logUtil(this), jgetf_FAILURE(TransformInfoEntity__uget_commonStrings(this)), this, jgetf_delete(TransformInfoEntity__uget_commonStrings(this)), l_e)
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
func TransformInfoEntity__m_get_3__pSOO(this int64, p_name int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
	_ = l_transformInfoData
	if (jexc != 0) {
		return 0
	}
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(l_transformInfoData), l_name)
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_keysAndValues)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_hashMap != 0))) {
		var l_anyType int64 = jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIG(l_transformInfoData))
		_ = l_anyType
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_anyType != 0))) {
			var l_string int64 = l_anyType
			_ = l_string
			jm_put_2__hSO(l_hashMap, jgetf_OBJECTCONFIG(l_transformInfoData), jr_newString1(Encoder__s_decode_1__hS(l_string)))
			if (jexc != 0) {
				return 0
			}
		}
		var l_objectData int64 = jm_get_1__hS(l_hashMap, jgetf_DATA(l_transformInfoData))
		_ = l_objectData
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_objectData != 0))) {
			var l_string int64 = l_objectData
			_ = l_string
			jm_put_2__hSO(l_hashMap, jgetf_DATA(l_transformInfoData), jr_newString1(Encoder__s_decode_1__hS(l_string)))
			if (jexc != 0) {
				return 0
			}
		}
		return jm_getInstance_3__hOOO(TransformInfoEntity__uget_transformInfoFactoryInterface(this), l_hashMap, l_propertiesHashMap, l_pageContext)
	} else {
		return 0
	}
	return 0
	return 0
}
func TransformInfoEntity__m_getObjectConfigs_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_objectConfigVector int64 = BasicArrayListD__new_0()
	_ = l_objectConfigVector
	if (jexc != 0) {
		return 0
	}
	var l_objectConfigColumnVector int64 = jm_getColumnWhere_3__hSSS(this, jgetf_OBJECTCONFIG(TransformInfoData__s_getInstance_0()), jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
	_ = l_objectConfigColumnVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_objectConfigColumnVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N76768 bool = true
		_ = jfirst_N76768
		for {
			if (!jfirst_N76768) {
				l_i = ji((l_i + 1))
			}
			jfirst_N76768 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_objectConfigString int64 = jm_get_1__hI(l_objectConfigColumnVector, l_i)
			_ = l_objectConfigString
			if (jexc != 0) {
				break
			}
			l_objectConfigString = jr_newString1(Encoder__s_decode_1__hS(l_objectConfigString))
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(l_objectConfigVector, jm_getInstance_3__hOOU(TransformInfoEntity__uget_transformInfoObjectConfigAndManipulatorFactoryInterface(this), TransformInfoEntity__uget_abeClientInformation(this), this, DomDocumentHelper__s_create_1__hS(l_objectConfigString)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_objectConfigVector
	return 0
	return 0
}
func TransformInfoEntity__m_getNames_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_viewNameVector int64 = BasicArrayListD__new_0()
	_ = l_viewNameVector
	if (jexc != 0) {
		return 0
	}
	var l_columnVector int64 = jm_getColumnWhere_3__hSSS(this, jgetf_NAME(TransformInfoData__s_getInstance_0()), jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
	_ = l_columnVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_columnVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N77317 bool = true
		_ = jfirst_N77317
		for {
			if (!jfirst_N77317) {
				l_i = ji((l_i + 1))
			}
			jfirst_N77317 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_viewNameString int64 = jm_get_1__hI(l_columnVector, l_i)
			_ = l_viewNameString
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_viewNameVector, l_viewNameString)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_viewNameVector
	return 0
	return 0
}
func TransformInfoEntity__m_createTableStatement_0(this int64) int64 {
	var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
	_ = l_transformInfoData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(TransformInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfoEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_START(TransformInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NAME(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_OBJECTFILENAME(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_OBJECT(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_OBJECTCONFIGFILENAME(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_OBJECTCONFIG(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TEMPLATEFILENAME(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TEMPLATE(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_DATAFILENAME(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_DATA(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TIMECREATED(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(TransformInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_PRIMARY_KEY(TransformInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NAME(l_transformInfoData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_END(TransformInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func TransformInfoEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func TransformInfoEntity__m_update_1__pO(this int64, p_updatedValues int64) int64 {
	var l_updatedValues int64 = p_updatedValues
	_ = l_updatedValues
	AbSqlBean__m_updateWhere_3__hSOO(this, jgetf_NAME(TransformInfoData__s_getInstance_0()), jm_get_1__hS(l_updatedValues, jgetf_NAME(TransformInfoData__s_getInstance_0())), l_updatedValues)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
var jls_1b845dc4912b int64 = 0

