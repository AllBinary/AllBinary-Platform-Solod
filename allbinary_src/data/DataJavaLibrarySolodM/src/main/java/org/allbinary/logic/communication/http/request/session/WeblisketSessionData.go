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
// jpackage org.allbinary.logic.communication.http.request.session
// jclass WeblisketSessionData extends Object
var WeblisketSessionData__sinit int64 = 0
var WeblisketSessionData__sv_INVALIDATESESSION int64 = 0
func WeblisketSessionData__sget_INVALIDATESESSION() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_INVALIDATESESSION
	return 0
}
func WeblisketSessionData__sset_INVALIDATESESSION(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_INVALIDATESESSION = v
	return v
	return 0
}
var WeblisketSessionData__sv_ATTEMPTS int64 = 0
func WeblisketSessionData__sget_ATTEMPTS() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_ATTEMPTS
	return 0
}
func WeblisketSessionData__sset_ATTEMPTS(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_ATTEMPTS = v
	return v
	return 0
}
var WeblisketSessionData__sv_TIMEOUT int64 = 0
func WeblisketSessionData__sget_TIMEOUT() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_TIMEOUT
	return 0
}
func WeblisketSessionData__sset_TIMEOUT(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_TIMEOUT = v
	return v
	return 0
}
var WeblisketSessionData__sv_REMOVABLEUSERNAME int64 = 0
func WeblisketSessionData__sget_REMOVABLEUSERNAME() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_REMOVABLEUSERNAME
	return 0
}
func WeblisketSessionData__sset_REMOVABLEUSERNAME(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_REMOVABLEUSERNAME = v
	return v
	return 0
}
var WeblisketSessionData__sv_REMOVABLEPASSWORD int64 = 0
func WeblisketSessionData__sget_REMOVABLEPASSWORD() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_REMOVABLEPASSWORD
	return 0
}
func WeblisketSessionData__sset_REMOVABLEPASSWORD(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_REMOVABLEPASSWORD = v
	return v
	return 0
}
var WeblisketSessionData__sv_REMOVABLENEWPASSWORD int64 = 0
func WeblisketSessionData__sget_REMOVABLENEWPASSWORD() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_REMOVABLENEWPASSWORD
	return 0
}
func WeblisketSessionData__sset_REMOVABLENEWPASSWORD(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_REMOVABLENEWPASSWORD = v
	return v
	return 0
}
var WeblisketSessionData__sv_REMOVABLEREENTERNEWPASSWORD int64 = 0
func WeblisketSessionData__sget_REMOVABLEREENTERNEWPASSWORD() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_REMOVABLEREENTERNEWPASSWORD
	return 0
}
func WeblisketSessionData__sset_REMOVABLEREENTERNEWPASSWORD(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_REMOVABLEREENTERNEWPASSWORD = v
	return v
	return 0
}
var WeblisketSessionData__sv_AUTHENTICATED int64 = 0
func WeblisketSessionData__sget_AUTHENTICATED() int64 {
	WeblisketSessionData__clinit()
	return WeblisketSessionData__sv_AUTHENTICATED
	return 0
}
func WeblisketSessionData__sset_AUTHENTICATED(v int64) int64 {
	WeblisketSessionData__clinit()
	WeblisketSessionData__sv_AUTHENTICATED = v
	return v
	return 0
}
func WeblisketSessionData__clinit() int64 {
	if (WeblisketSessionData__sinit != 0) {
		return 0
	}
	WeblisketSessionData__sinit = 1
	Object__clinit()
	WeblisketSessionData__sv_INVALIDATESESSION = jr_literal(&jls_32c9b1435510, "SESSION_INVALIDATE_SESSION")
	WeblisketSessionData__sv_ATTEMPTS = jr_literal(&jls_7cc1a0275236, "SESSION_ATTEMPTS")
	WeblisketSessionData__sv_TIMEOUT = jr_literal(&jls_2529a1258871, "SESSION_TIMEOUT")
	WeblisketSessionData__sv_REMOVABLEUSERNAME = jr_literal(&jls_4731e8067c6b, "SESSION_REMOVABLE_USER_NAME")
	WeblisketSessionData__sv_REMOVABLEPASSWORD = jr_literal(&jls_52dc1148d4a1, "SESSION_REMOVABLE_PASSWORD")
	WeblisketSessionData__sv_REMOVABLENEWPASSWORD = jr_literal(&jls_b0e130a4c4a2, "SESSION_REMOVABLE_NEW_PASSWORD")
	WeblisketSessionData__sv_REMOVABLEREENTERNEWPASSWORD = jr_literal(&jls_f79612b3614b, "SESSION_REMOVABLE_REENTER_NEW_PASSWORD")
	WeblisketSessionData__sv_AUTHENTICATED = jr_literal(&jls_7977666d420c, "SESSION_AUTHENTICATED")
	return 0
	return 0
}
func WeblisketSessionData__initFields(this int64) int64 {
	return 0
	return 0
}
func WeblisketSessionData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WeblisketSessionData__initFields(this)
	return 0
	return 0
}
func WeblisketSessionData__new_0() int64 {
	WeblisketSessionData__clinit()
	var this int64 = jnew(jcid_WeblisketSessionData, jsize_WeblisketSessionData)
	_ = this
	WeblisketSessionData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_32c9b1435510 int64 = 0
var jls_7cc1a0275236 int64 = 0
var jls_2529a1258871 int64 = 0
var jls_4731e8067c6b int64 = 0
var jls_52dc1148d4a1 int64 = 0
var jls_b0e130a4c4a2 int64 = 0
var jls_f79612b3614b int64 = 0
var jls_7977666d420c int64 = 0

