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
// jpackage org.allbinary.graphics.j2me.workarea.tools
// jclass GraphicItemFactory extends Object
// jfield GraphicItemFactory graphicItems DEFAULT
var GraphicItemFactory__sinit int64 = 0
var GraphicItemFactory__sv_instance int64 = 0
func GraphicItemFactory__sget_instance() int64 {
	GraphicItemFactory__clinit()
	return GraphicItemFactory__sv_instance
	return 0
}
func GraphicItemFactory__sset_instance(v int64) int64 {
	GraphicItemFactory__clinit()
	GraphicItemFactory__sv_instance = v
	return v
	return 0
}
func GraphicItemFactory__clinit() int64 {
	if (GraphicItemFactory__sinit != 0) {
		return 0
	}
	GraphicItemFactory__sinit = 1
	Object__clinit()
	GraphicItemFactory__sv_instance = GraphicItemFactory__new_0()
	return 0
	return 0
}
func GraphicItemFactory__initFields(this int64) int64 {
	GraphicItemFactory__uset_DEFAULT(this, SelectionToolFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GraphicItemFactory__s_getInstance_0() int64 {
	GraphicItemFactory__clinit()
	return GraphicItemFactory__sget_instance()
	return 0
	return 0
}
func GraphicItemFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GraphicItemFactory__initFields(this)
	GraphicItemFactory__uset_graphicItems(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(GraphicItemFactory__uget_graphicItems(this), LinesGraphicItem__s_getStaticName_0(), LinesGraphicItemFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GraphicItemFactory__new_0() int64 {
	GraphicItemFactory__clinit()
	var this int64 = jnew(jcid_GraphicItemFactory, jsize_GraphicItemFactory)
	_ = this
	GraphicItemFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GraphicItemFactory__m_getInstance_1__pS(this int64, p_itemName int64) int64 {
	var l_itemName int64 = p_itemName
	_ = l_itemName
	var l_graphicsItemInterfaceFactoryInterface int64 = jm_get_1__hS(GraphicItemFactory__uget_graphicItems(this), l_itemName)
	_ = l_graphicsItemInterfaceFactoryInterface
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_graphicsItemInterfaceFactoryInterface == 0))) {
		l_graphicsItemInterfaceFactoryInterface = GraphicItemFactory__uget_DEFAULT(this)
	}
	return l_graphicsItemInterfaceFactoryInterface
	return 0
	return 0
}
func GraphicItemFactory__m_getInstance_1__pO(this int64, p_graphicItemNodeList int64) int64 {
	var l_graphicItemNodeList int64 = p_graphicItemNodeList
	_ = l_graphicItemNodeList
	var l_numberOfItems int64 = jm_size_0(l_graphicItemNodeList)
	_ = l_numberOfItems
	if (jexc != 0) {
		return 0
	}
	var l_graphicItemHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_graphicItemHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(LOGGING__s_contains_1__hU(LOGGING__sget_MENUEVENT())) {
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69971 bool = true
		_ = jfirst_N69971
		for {
			if (!jfirst_N69971) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69971 = false
			if (!jt(jb((l_index < l_numberOfItems)))) {
				break
			}
			var l_graphicItem int64 = GraphicItemBuilder__s_getInstance_1__hO(jm_get_1__hI(l_graphicItemNodeList, l_index))
			_ = l_graphicItem
			if (jexc != 0) {
				break
			}
			jm_put_2__hUO(l_graphicItemHashMap, jm_getTreeNode_0(l_graphicItem), l_graphicItem)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_graphicItemHashMap
	return 0
	return 0
}

