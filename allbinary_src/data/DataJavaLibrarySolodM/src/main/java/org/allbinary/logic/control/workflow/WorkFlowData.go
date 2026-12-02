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
// jpackage org.allbinary.logic.control.workflow
// jclass WorkFlowData extends Object
// jfield WorkFlowData WORKFLOWS WORKFLOW NAME DATA
var WorkFlowData__sinit int64 = 0
var WorkFlowData__sv_instance int64 = 0
func WorkFlowData__sget_instance() int64 {
	WorkFlowData__clinit()
	return WorkFlowData__sv_instance
	return 0
}
func WorkFlowData__sset_instance(v int64) int64 {
	WorkFlowData__clinit()
	WorkFlowData__sv_instance = v
	return v
	return 0
}
func WorkFlowData__clinit() int64 {
	if (WorkFlowData__sinit != 0) {
		return 0
	}
	WorkFlowData__sinit = 1
	Object__clinit()
	WorkFlowData__sv_instance = WorkFlowData__new_0()
	return 0
	return 0
}
func WorkFlowData__initFields(this int64) int64 {
	WorkFlowData__uset_WORKFLOWS(this, jr_literal(&jls_ddfe79ffa68f, "WORKFLOWS"))
	if (jexc != 0) {
		return 0
	}
	WorkFlowData__uset_WORKFLOW(this, jr_literal(&jls_0a701510b604, "WORKFLOW"))
	if (jexc != 0) {
		return 0
	}
	WorkFlowData__uset_NAME(this, jr_literal(&jls_8c39969331c7, "WORKFLOW_NAME"))
	if (jexc != 0) {
		return 0
	}
	WorkFlowData__uset_DATA(this, jr_literal(&jls_59df43046caf, "WORKFLOW_DATA"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowData__s_getInstance_0() int64 {
	WorkFlowData__clinit()
	return WorkFlowData__sget_instance()
	return 0
	return 0
}
func WorkFlowData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkFlowData__initFields(this)
	return 0
	return 0
}
func WorkFlowData__new_0() int64 {
	WorkFlowData__clinit()
	var this int64 = jnew(jcid_WorkFlowData, jsize_WorkFlowData)
	_ = this
	WorkFlowData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_ddfe79ffa68f int64 = 0
var jls_0a701510b604 int64 = 0
var jls_8c39969331c7 int64 = 0
var jls_59df43046caf int64 = 0

