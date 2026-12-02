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
// jpackage org.allbinary.business.user.commerce.money.payment.types
// jclass AuthorizationType extends Object
// jfield AuthorizationType name
var AuthorizationType__sinit int64 = 0
func AuthorizationType__clinit() int64 {
	if (AuthorizationType__sinit != 0) {
		return 0
	}
	AuthorizationType__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AuthorizationType__initFields(this int64) int64 {
	return 0
	return 0
}
func AuthorizationType__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthorizationType__initFields(this)
	AuthorizationType__uset_name(this, l_name)
	return 0
	return 0
}
func AuthorizationType__new_1(p_name int64) int64 {
	AuthorizationType__clinit()
	var this int64 = jnew(jcid_AuthorizationType, jsize_AuthorizationType)
	_ = this
	AuthorizationType__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthorizationType__m_toString_0(this int64) int64 {
	return AuthorizationType__uget_name(this)
	return 0
	return 0
}

