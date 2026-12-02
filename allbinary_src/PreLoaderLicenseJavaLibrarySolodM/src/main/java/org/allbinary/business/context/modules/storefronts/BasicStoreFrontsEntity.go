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
// jpackage org.allbinary.business.context.modules.storefronts
// jclass BasicStoreFrontsEntity extends InitSql
// jfield BasicStoreFrontsEntity logUtil tableName
var BasicStoreFrontsEntity__sinit int64 = 0
func BasicStoreFrontsEntity__clinit() int64 {
	if (BasicStoreFrontsEntity__sinit != 0) {
		return 0
	}
	BasicStoreFrontsEntity__sinit = 1
	InitSql__clinit()
	return 0
	return 0
}
func BasicStoreFrontsEntity__initFields(this int64) int64 {
	BasicStoreFrontsEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicStoreFrontsEntity__uset_tableName(this, jr_literal(&jls_6082c8199bb2, "storefronts"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicStoreFrontsEntity__init_0(this int64) int64 {
	InitSql__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	BasicStoreFrontsEntity__initFields(this)
	jm_setTable_1__hS(this, BasicStoreFrontsEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicStoreFrontsEntity__new_0() int64 {
	BasicStoreFrontsEntity__clinit()
	var this int64 = jnew(jcid_BasicStoreFrontsEntity, jsize_BasicStoreFrontsEntity)
	_ = this
	BasicStoreFrontsEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicStoreFrontsEntity__m_getStoreFrontInterface_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_name)
	if (jexc != 0) {
		return 0
	}
	var l_storeHashMap int64 = InitSql__m_getRow_1__hO(this, l_keysAndValues)
	_ = l_storeHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeHashMap == 0))) {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_02eea8aec127, "No Such Store: "), l_name)))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_FACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(BasicStoreFrontsEntity__uget_logUtil(this), jr_concat(jr_literal(&jls_9fda4a78ec70, "StoreFront: "), jm_toString_0(l_storeHashMap)), this, jr_literal(&jls_d1ef2ac03d80, "getStore()"))
		if (jexc != 0) {
			return 0
		}
	}
	return BasicStoreFront__new_1(l_storeHashMap)
	return 0
	return 0
}
var jls_6082c8199bb2 int64 = 0
var jls_02eea8aec127 int64 = 0
var jls_9fda4a78ec70 int64 = 0
var jls_d1ef2ac03d80 int64 = 0

