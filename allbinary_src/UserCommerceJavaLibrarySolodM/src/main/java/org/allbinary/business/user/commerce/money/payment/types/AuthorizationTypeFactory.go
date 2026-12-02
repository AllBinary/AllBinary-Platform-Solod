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
// jclass AuthorizationTypeFactory extends Object
// jfield AuthorizationTypeFactory NONE VOICE RETINAL IMAGE DNA PRINT CHIP
var AuthorizationTypeFactory__sinit int64 = 0
var AuthorizationTypeFactory__sv_instance int64 = 0
func AuthorizationTypeFactory__sget_instance() int64 {
	AuthorizationTypeFactory__clinit()
	return AuthorizationTypeFactory__sv_instance
	return 0
}
func AuthorizationTypeFactory__sset_instance(v int64) int64 {
	AuthorizationTypeFactory__clinit()
	AuthorizationTypeFactory__sv_instance = v
	return v
	return 0
}
func AuthorizationTypeFactory__clinit() int64 {
	if (AuthorizationTypeFactory__sinit != 0) {
		return 0
	}
	AuthorizationTypeFactory__sinit = 1
	Object__clinit()
	AuthorizationTypeFactory__sv_instance = AuthorizationTypeFactory__new_0()
	return 0
	return 0
}
func AuthorizationTypeFactory__initFields(this int64) int64 {
	AuthorizationTypeFactory__uset_NONE(this, AuthorizationType__new_1(jr_literal(&jls_fa1f59a407fd, "None")))
	if (jexc != 0) {
		return 0
	}
	AuthorizationTypeFactory__uset_VOICE(this, AuthorizationType__new_1(jr_literal(&jls_168d724d0ace, "Voice")))
	if (jexc != 0) {
		return 0
	}
	AuthorizationTypeFactory__uset_RETINAL(this, AuthorizationType__new_1(jr_literal(&jls_5f861dab58a3, "Retinal")))
	if (jexc != 0) {
		return 0
	}
	AuthorizationTypeFactory__uset_IMAGE(this, AuthorizationType__new_1(jr_literal(&jls_10c1b972191c, "Image")))
	if (jexc != 0) {
		return 0
	}
	AuthorizationTypeFactory__uset_DNA(this, AuthorizationType__new_1(jr_literal(&jls_0e0ce2483a98, "DNA")))
	if (jexc != 0) {
		return 0
	}
	AuthorizationTypeFactory__uset_PRINT(this, AuthorizationType__new_1(jr_literal(&jls_c8a2a9a51b75, "Print")))
	if (jexc != 0) {
		return 0
	}
	AuthorizationTypeFactory__uset_CHIP(this, AuthorizationType__new_1(jr_literal(&jls_02779fa9c487, "Chip")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthorizationTypeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AuthorizationTypeFactory__initFields(this)
	return 0
}
func AuthorizationTypeFactory__new_0() int64 {
	AuthorizationTypeFactory__clinit()
	var this int64 = jnew(jcid_AuthorizationTypeFactory, jsize_AuthorizationTypeFactory)
	_ = this
	AuthorizationTypeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthorizationTypeFactory__s_getInstance_0() int64 {
	AuthorizationTypeFactory__clinit()
	return AuthorizationTypeFactory__sget_instance()
	return 0
	return 0
}
var jls_fa1f59a407fd int64 = 0
var jls_168d724d0ace int64 = 0
var jls_5f861dab58a3 int64 = 0
var jls_10c1b972191c int64 = 0
var jls_0e0ce2483a98 int64 = 0
var jls_c8a2a9a51b75 int64 = 0
var jls_02779fa9c487 int64 = 0

