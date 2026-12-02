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
// jpackage org.allbinary.logic.visual.transform.info.objectConfig.generator
// jclass BasicGenerator extends TransformInfoObjectConfigGenerator
// jfield BasicGenerator logUtil
var BasicGenerator__sinit int64 = 0
func BasicGenerator__clinit() int64 {
	if (BasicGenerator__sinit != 0) {
		return 0
	}
	BasicGenerator__sinit = 1
	TransformInfoObjectConfigGenerator__clinit()
	return 0
	return 0
}
func BasicGenerator__initFields(this int64) int64 {
	BasicGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicGenerator__init_0(this int64) int64 {
	TransformInfoObjectConfigGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicGenerator__initFields(this)
	return 0
	return 0
}
func BasicGenerator__new_0() int64 {
	BasicGenerator__clinit()
	var this int64 = jnew(jcid_BasicGenerator, jsize_BasicGenerator)
	_ = this
	BasicGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicGenerator__m_process_1__pS(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(BasicGenerator__uget_logUtil(this), jr_literal(&jls_a3838f896666, "Processing"), this, jgetf_PROCESS(BasicGenerator__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return l_input
	return 0
	return 0
}
var jls_a3838f896666 int64 = 0

