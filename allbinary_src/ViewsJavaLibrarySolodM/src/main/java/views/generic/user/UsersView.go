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
// jpackage views.generic.user
// jclass UsersView extends HttpStoreComponentView implements DomNodeInterface
// jfield UsersView logUtil userVector
var UsersView__sinit int64 = 0
func UsersView__clinit() int64 {
	if (UsersView__sinit != 0) {
		return 0
	}
	UsersView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func UsersView__initFields(this int64) int64 {
	UsersView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UsersView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	UsersView__initFields(this)
	return 0
	return 0
}
func UsersView__new_1(p_transformInfoInterface int64) int64 {
	UsersView__clinit()
	var this int64 = jnew(jcid_UsersView, jsize_UsersView)
	_ = this
	UsersView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UsersView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_usersNode int64 = jm_createElement_1__hS(l_document, UsersData__sget_NAME())
		_ = l_usersNode
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(UsersView__uget_userVector(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N73523 bool = true
			_ = jfirst_N73523
			for {
				if (!jfirst_N73523) {
					l_index = ji((l_index + 1))
				}
				jfirst_N73523 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_userInterface int64 = jm_get_1__hI(UsersView__uget_userVector(this), l_index)
				_ = l_userInterface
				if (jexc != 0) {
					break
				}
				if jt(jb((l_userInterface != 0))) {
					var l_node int64 = jm_toXmlNode_1__hO(UserDomNode__new_1(l_userInterface), l_document)
					_ = l_node
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hO(l_usersNode, l_node)
					if (jexc != 0) {
						break
					}
				} else {
					jm_putF_3__hSOS(UsersView__uget_logUtil(this), jr_literal(&jls_aa6530d8ca1b, "UserHelper"), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_usersNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UsersView__uget_logUtil(this), jgetf_FAILURE(UsersView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UsersView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UsersView__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		return HttpStoreComponentView__m_view_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UsersView__uget_logUtil(this), jgetf_EXCEPTION(UsersView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_aa6530d8ca1b int64 = 0
var jls_8cdc0846775d int64 = 0
var jls_31561f353a43 int64 = 0

