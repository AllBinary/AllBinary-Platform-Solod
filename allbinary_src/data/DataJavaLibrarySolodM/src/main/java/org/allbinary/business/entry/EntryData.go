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
// jpackage org.allbinary.business.entry
// jclass EntryData extends Object
// jfield EntryData ID ENCRYPTION TIMECREATED LASTMODIFIED DEFAULT SPECIAL ENABLE YES NO
var EntryData__sinit int64 = 0
var EntryData__sv_instance int64 = 0
func EntryData__sget_instance() int64 {
	EntryData__clinit()
	return EntryData__sv_instance
	return 0
}
func EntryData__sset_instance(v int64) int64 {
	EntryData__clinit()
	EntryData__sv_instance = v
	return v
	return 0
}
func EntryData__clinit() int64 {
	if (EntryData__sinit != 0) {
		return 0
	}
	EntryData__sinit = 1
	Object__clinit()
	EntryData__sv_instance = EntryData__new_0()
	return 0
	return 0
}
func EntryData__initFields(this int64) int64 {
	EntryData__uset_ID(this, jr_literal(&jls_eb77e57d500a, "ENTRY_ID"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_ENCRYPTION(this, jr_literal(&jls_0f74634fe02d, "ENTRY_ENCRYPTION"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_TIMECREATED(this, jr_literal(&jls_b4631889997e, "ENTRY_TIMECREATED"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_LASTMODIFIED(this, jr_literal(&jls_667cb4c1f1e3, "ENTRY_LASTMODIFIED"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_DEFAULT(this, jr_literal(&jls_4c46f28bb83b, "ENTRY_DEFAULT"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_SPECIAL(this, jr_literal(&jls_ca509f9ab329, "ENTRY_SPECIAL"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_ENABLE(this, jr_literal(&jls_a01862bcc7b9, "ENTRY_ENABLE"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_YES(this, jr_literal(&jls_5e456c8641f1, "Yes"))
	if (jexc != 0) {
		return 0
	}
	EntryData__uset_NO(this, jr_literal(&jls_8b3c0854a2df, "No"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EntryData__s_getInstance_0() int64 {
	EntryData__clinit()
	return EntryData__sget_instance()
	return 0
	return 0
}
func EntryData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EntryData__initFields(this)
	return 0
	return 0
}
func EntryData__new_0() int64 {
	EntryData__clinit()
	var this int64 = jnew(jcid_EntryData, jsize_EntryData)
	_ = this
	EntryData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_eb77e57d500a int64 = 0
var jls_0f74634fe02d int64 = 0
var jls_b4631889997e int64 = 0
var jls_667cb4c1f1e3 int64 = 0
var jls_4c46f28bb83b int64 = 0
var jls_ca509f9ab329 int64 = 0
var jls_a01862bcc7b9 int64 = 0
var jls_5e456c8641f1 int64 = 0
var jls_8b3c0854a2df int64 = 0

