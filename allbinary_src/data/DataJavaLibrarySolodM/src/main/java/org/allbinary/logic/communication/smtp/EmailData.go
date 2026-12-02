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
// jpackage org.allbinary.logic.communication.smtp
// jclass EmailData extends Object
var EmailData__sinit int64 = 0
var EmailData__sv_SERVER int64 = 0
func EmailData__sget_SERVER() int64 {
	EmailData__clinit()
	return EmailData__sv_SERVER
	return 0
}
func EmailData__sset_SERVER(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_SERVER = v
	return v
	return 0
}
var EmailData__sv_NAME int64 = 0
func EmailData__sget_NAME() int64 {
	EmailData__clinit()
	return EmailData__sv_NAME
	return 0
}
func EmailData__sset_NAME(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_NAME = v
	return v
	return 0
}
var EmailData__sv_FROM int64 = 0
func EmailData__sget_FROM() int64 {
	EmailData__clinit()
	return EmailData__sv_FROM
	return 0
}
func EmailData__sset_FROM(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_FROM = v
	return v
	return 0
}
var EmailData__sv_TO int64 = 0
func EmailData__sget_TO() int64 {
	EmailData__clinit()
	return EmailData__sv_TO
	return 0
}
func EmailData__sset_TO(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_TO = v
	return v
	return 0
}
var EmailData__sv_CC int64 = 0
func EmailData__sget_CC() int64 {
	EmailData__clinit()
	return EmailData__sv_CC
	return 0
}
func EmailData__sset_CC(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_CC = v
	return v
	return 0
}
var EmailData__sv_BCC int64 = 0
func EmailData__sget_BCC() int64 {
	EmailData__clinit()
	return EmailData__sv_BCC
	return 0
}
func EmailData__sset_BCC(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_BCC = v
	return v
	return 0
}
var EmailData__sv_SUBJECT int64 = 0
func EmailData__sget_SUBJECT() int64 {
	EmailData__clinit()
	return EmailData__sv_SUBJECT
	return 0
}
func EmailData__sset_SUBJECT(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_SUBJECT = v
	return v
	return 0
}
var EmailData__sv_CONTENT int64 = 0
func EmailData__sget_CONTENT() int64 {
	EmailData__clinit()
	return EmailData__sv_CONTENT
	return 0
}
func EmailData__sset_CONTENT(v int64) int64 {
	EmailData__clinit()
	EmailData__sv_CONTENT = v
	return v
	return 0
}
func EmailData__clinit() int64 {
	if (EmailData__sinit != 0) {
		return 0
	}
	EmailData__sinit = 1
	Object__clinit()
	EmailData__sv_SERVER = jr_literal(&jls_0068111b002d, "EMAIL_SERVER")
	EmailData__sv_NAME = jr_literal(&jls_eaca9256dce5, "EMAIL_NAME")
	EmailData__sv_FROM = jr_literal(&jls_9f742aaaf381, "EMAIL_FROM")
	EmailData__sv_TO = jr_literal(&jls_86aa0cee8f32, "EMAIL_TO")
	EmailData__sv_CC = jr_literal(&jls_230eaff6ba28, "EMAIL_CC")
	EmailData__sv_BCC = jr_literal(&jls_99fff4b284ed, "EMAIL_BCC")
	EmailData__sv_SUBJECT = jr_literal(&jls_005f1e9c93eb, "EMAIL_SUBJECT")
	EmailData__sv_CONTENT = jr_literal(&jls_2d901d48caba, "EMAIL_CONTENT")
	return 0
	return 0
}
func EmailData__initFields(this int64) int64 {
	return 0
	return 0
}
func EmailData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EmailData__initFields(this)
	return 0
	return 0
}
func EmailData__new_0() int64 {
	EmailData__clinit()
	var this int64 = jnew(jcid_EmailData, jsize_EmailData)
	_ = this
	EmailData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_0068111b002d int64 = 0
var jls_eaca9256dce5 int64 = 0
var jls_9f742aaaf381 int64 = 0
var jls_86aa0cee8f32 int64 = 0
var jls_230eaff6ba28 int64 = 0
var jls_99fff4b284ed int64 = 0
var jls_005f1e9c93eb int64 = 0
var jls_2d901d48caba int64 = 0

