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
// jpackage views.generic.inventory
// jclass InventoryView extends HttpStoreComponentView implements DomNodeInterface
// jfield InventoryView logUtil
var InventoryView__sinit int64 = 0
func InventoryView__clinit() int64 {
	if (InventoryView__sinit != 0) {
		return 0
	}
	InventoryView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func InventoryView__initFields(this int64) int64 {
	InventoryView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	InventoryView__initFields(this)
	return 0
	return 0
}
func InventoryView__new_1(p_transformInfoInterface int64) int64 {
	InventoryView__clinit()
	var this int64 = jnew(jcid_InventoryView, jsize_InventoryView)
	_ = this
	InventoryView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InventoryView__uget_logUtil(this), jr_literal(&jls_86170c957bd7, "Starting"), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
			if (jexc != 0) {
				break
			}
		}
		var l_inventoryEntityInterface int64 = jm_getInventoryEntityInstance_0(InventoryEntityFactory__s_getInstance_0())
		_ = l_inventoryEntityInterface
		if (jexc != 0) {
			break
		}
		var l_inventoryNode int64 = jm_createElement_1__hS(l_document, InventoryData__sget_INVENTORY())
		_ = l_inventoryNode
		if (jexc != 0) {
			break
		}
		var l_itemVector int64 = jm_getItems_1__hU(l_inventoryEntityInterface, StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(jm_getTransformInfoInterface_0(this))))
		_ = l_itemVector
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_inventoryNode, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, SearchData__sget_TOTAL_NUMBER_ITEMS_ON_THIS_PAGE(), jm_toString_0(Integer__new_1(jm_size_0(l_itemVector)))))
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_itemVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75994 bool = true
			_ = jfirst_N75994
			for {
				if (!jfirst_N75994) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75994 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_itemInterface int64 = jm_get_1__hI(l_itemVector, l_index)
				_ = l_itemInterface
				if (jexc != 0) {
					break
				}
				if jt(jb((l_itemInterface != 0))) {
					var l_node int64 = jm_toXmlNode_1__hO(BasicItemView__new_2(l_itemInterface, BasicArrayListD__new_0()), l_document)
					_ = l_node
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hO(l_inventoryNode, l_node)
					if (jexc != 0) {
						break
					}
				} else {
					jm_putF_3__hSOS(InventoryView__uget_logUtil(this), jr_literal(&jls_2ffc55863be9, "Inventory"), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_inventoryNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryView__uget_logUtil(this), jgetf_FAILURE(InventoryView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func InventoryView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryView__m_view_0(this int64) int64 {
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
		var l_error int64 = jr_literal(&jls_c3640bfdfdd1, "Failed to view Inventory")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryView__uget_logUtil(this), jgetf_EXCEPTION(InventoryView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_86170c957bd7 int64 = 0
var jls_8cdc0846775d int64 = 0
var jls_2ffc55863be9 int64 = 0
var jls_c3640bfdfdd1 int64 = 0
var jls_31561f353a43 int64 = 0

