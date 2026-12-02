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
// jpackage org.allbinary.logic.communication.sql
// jclass AbSqlData extends Object
var AbSqlData__sinit int64 = 0
var AbSqlData__sv_ANYSINGLECHARACTERMATCH int64 = 0
func AbSqlData__sget_ANYSINGLECHARACTERMATCH() int64 {
	AbSqlData__clinit()
	return AbSqlData__sv_ANYSINGLECHARACTERMATCH
	return 0
}
func AbSqlData__sset_ANYSINGLECHARACTERMATCH(v int64) int64 {
	AbSqlData__clinit()
	AbSqlData__sv_ANYSINGLECHARACTERMATCH = v
	return v
	return 0
}
var AbSqlData__sv_ANYMULTICHARACTERMATCH int64 = 0
func AbSqlData__sget_ANYMULTICHARACTERMATCH() int64 {
	AbSqlData__clinit()
	return AbSqlData__sv_ANYMULTICHARACTERMATCH
	return 0
}
func AbSqlData__sset_ANYMULTICHARACTERMATCH(v int64) int64 {
	AbSqlData__clinit()
	AbSqlData__sv_ANYMULTICHARACTERMATCH = v
	return v
	return 0
}
var AbSqlData__sv_MAXNUM int64 = 0
func AbSqlData__sget_MAXNUM() int64 {
	AbSqlData__clinit()
	return AbSqlData__sv_MAXNUM
	return 0
}
func AbSqlData__sset_MAXNUM(v int64) int64 {
	AbSqlData__clinit()
	AbSqlData__sv_MAXNUM = v
	return v
	return 0
}
var AbSqlData__sv_MINSTRING int64 = 0
func AbSqlData__sget_MINSTRING() int64 {
	AbSqlData__clinit()
	return AbSqlData__sv_MINSTRING
	return 0
}
func AbSqlData__sset_MINSTRING(v int64) int64 {
	AbSqlData__clinit()
	AbSqlData__sv_MINSTRING = v
	return v
	return 0
}
var AbSqlData__sv_MAXSTRING int64 = 0
func AbSqlData__sget_MAXSTRING() int64 {
	AbSqlData__clinit()
	return AbSqlData__sv_MAXSTRING
	return 0
}
func AbSqlData__sset_MAXSTRING(v int64) int64 {
	AbSqlData__clinit()
	AbSqlData__sv_MAXSTRING = v
	return v
	return 0
}
var AbSqlData__sv_MAXBLOB int64 = 0
func AbSqlData__sget_MAXBLOB() int64 {
	AbSqlData__clinit()
	return AbSqlData__sv_MAXBLOB
	return 0
}
func AbSqlData__sset_MAXBLOB(v int64) int64 {
	AbSqlData__clinit()
	AbSqlData__sv_MAXBLOB = v
	return v
	return 0
}
func AbSqlData__clinit() int64 {
	if (AbSqlData__sinit != 0) {
		return 0
	}
	AbSqlData__sinit = 1
	Object__clinit()
	AbSqlData__sv_ANYSINGLECHARACTERMATCH = jr_literal(&jls_25d24bba75a0, "_")
	AbSqlData__sv_ANYMULTICHARACTERMATCH = jr_literal(&jls_3d5e1d9c067a, "%")
	AbSqlData__sv_MAXNUM = 19
	AbSqlData__sv_MINSTRING = 1
	AbSqlData__sv_MAXSTRING = 255
	AbSqlData__sv_MAXBLOB = 32000
	return 0
	return 0
}
func AbSqlData__initFields(this int64) int64 {
	return 0
	return 0
}
func AbSqlData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbSqlData__initFields(this)
	return 0
	return 0
}
func AbSqlData__new_0() int64 {
	AbSqlData__clinit()
	var this int64 = jnew(jcid_AbSqlData, jsize_AbSqlData)
	_ = this
	AbSqlData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_25d24bba75a0 int64 = 0
var jls_3d5e1d9c067a int64 = 0

