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
// jpackage org.allbinary.logic.communication.log
// jclass TestRemoteLogUtil extends Object
var TestRemoteLogUtil__sinit int64 = 0
var TestRemoteLogUtil__sv_PATH int64 = 0
func TestRemoteLogUtil__sget_PATH() int64 {
	TestRemoteLogUtil__clinit()
	return TestRemoteLogUtil__sv_PATH
	return 0
}
func TestRemoteLogUtil__sset_PATH(v int64) int64 {
	TestRemoteLogUtil__clinit()
	TestRemoteLogUtil__sv_PATH = v
	return v
	return 0
}
func TestRemoteLogUtil__clinit() int64 {
	if (TestRemoteLogUtil__sinit != 0) {
		return 0
	}
	TestRemoteLogUtil__sinit = 1
	Object__clinit()
	TestRemoteLogUtil__sv_PATH = jr_literal(&jls_e460fff4c85e, "G:\\mnt\\bc\\mydev\\work\\allbinary_src\\licensing\\data\\")
	return 0
	return 0
}
func TestRemoteLogUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func TestRemoteLogUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TestRemoteLogUtil__initFields(this)
	jm_init_2__hUS(Globals__s_getInstance_0(), jm_getClassLoader_0(jr_classNameOf(this)), TestRemoteLogUtil__sget_PATH())
	if (jexc != 0) {
		return 0
	}
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	jm_put_4__hSSSO(l_logUtil, jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_4b74ebbd6baa, "Test"), jr_literal(&jls_474ed5e7953e, "TestClass"), Exception__new_1(jr_literal(&jls_6cb4d2f1850e, "Pretend Exception")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestRemoteLogUtil__new_0() int64 {
	TestRemoteLogUtil__clinit()
	var this int64 = jnew(jcid_TestRemoteLogUtil, jsize_TestRemoteLogUtil)
	_ = this
	TestRemoteLogUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TestRemoteLogUtil__s_main_1__pA(p_args int64) int64 {
	TestRemoteLogUtil__clinit()
	var l_args int64 = p_args
	_ = l_args
	TestRemoteLogUtil__new_0()
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e460fff4c85e int64 = 0
var jls_4b74ebbd6baa int64 = 0
var jls_474ed5e7953e int64 = 0
var jls_6cb4d2f1850e int64 = 0

