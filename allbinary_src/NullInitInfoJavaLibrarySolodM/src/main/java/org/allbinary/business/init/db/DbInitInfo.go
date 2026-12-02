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
// jpackage org.allbinary.business.init.db
// jclass DbInitInfo extends DbConnectionInfo
var DbInitInfo__sinit int64 = 0
func DbInitInfo__clinit() int64 {
	if (DbInitInfo__sinit != 0) {
		return 0
	}
	DbInitInfo__sinit = 1
	DbConnectionInfo__clinit()
	return 0
	return 0
}
func DbInitInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func DbInitInfo__init_2(this int64, p_initFileName int64, p_read int64) int64 {
	var l_initFileName int64 = p_initFileName
	_ = l_initFileName
	var l_read int64 = p_read
	_ = l_read
	DbConnectionInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DbInitInfo__initFields(this)
	return 0
	return 0
}
func DbInitInfo__new_2(p_initFileName int64, p_read int64) int64 {
	DbInitInfo__clinit()
	var this int64 = jnew(jcid_DbInitInfo, jsize_DbInitInfo)
	_ = this
	DbInitInfo__init_2(this, p_initFileName, p_read)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DbInitInfo__m_getUrl_0(this int64) int64 {
	var l_url int64 = DbConnectionInfo__m_getUrl_0(this)
	_ = l_url
	if (jexc != 0) {
		return 0
	}
	PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_2a26f12cec88, "Url: "), l_url), this, jr_literal(&jls_b008e0ee454a, "getUrl"))
	if (jexc != 0) {
		return 0
	}
	return l_url
	return 0
	return 0
}
func DbInitInfo__m_write_0(this int64) int64 {
	return 0
	return 0
}
func DbInitInfo__m_load_0(this int64) int64 {
	return 0
	return 0
}
func DbInitInfo__m_setHasRead_1__pZ(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	return 0
	return 0
}
var jls_2a26f12cec88 int64 = 0
var jls_b008e0ee454a int64 = 0

