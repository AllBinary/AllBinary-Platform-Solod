// Generated Code Do Not Modify
// jpackage org.allbinary.android
// jclass ViewSwapper extends Object
// jfield ViewSwapper rootViewId activity currentMainViewId mainViewArray topViewArray
var ViewSwapper__sinit int64 = 0
var ViewSwapper__sv_NULL_VIEW_ARRAY int64 = 0
func ViewSwapper__sget_NULL_VIEW_ARRAY() int64 {
	ViewSwapper__clinit()
	return ViewSwapper__sv_NULL_VIEW_ARRAY
	return 0
}
func ViewSwapper__sset_NULL_VIEW_ARRAY(v int64) int64 {
	ViewSwapper__clinit()
	ViewSwapper__sv_NULL_VIEW_ARRAY = v
	return v
	return 0
}
func ViewSwapper__clinit() int64 {
	if (ViewSwapper__sinit != 0) {
		return 0
	}
	ViewSwapper__sinit = 1
	Object__clinit()
	ViewSwapper__sv_NULL_VIEW_ARRAY = jr_newArray(0)
	return 0
	return 0
}
func ViewSwapper__initFields(this int64) int64 {
	ViewSwapper__uset_currentMainViewId(this, ((-1)))
	if (jexc != 0) {
		return 0
	}
	ViewSwapper__uset_mainViewArray(this, ViewSwapper__sget_NULL_VIEW_ARRAY())
	if (jexc != 0) {
		return 0
	}
	ViewSwapper__uset_topViewArray(this, ViewSwapper__sget_NULL_VIEW_ARRAY())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ViewSwapper__init_2(this int64, p_activity int64, p_rootViewId int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	var l_rootViewId int64 = p_rootViewId
	_ = l_rootViewId
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ViewSwapper__initFields(this)
	ViewSwapper__uset_activity(this, l_activity)
	ViewSwapper__uset_rootViewId(this, l_rootViewId)
	return 0
	return 0
}
func ViewSwapper__new_2(p_activity int64, p_rootViewId int64) int64 {
	ViewSwapper__clinit()
	var this int64 = jnew(jcid_ViewSwapper, jsize_ViewSwapper)
	_ = this
	ViewSwapper__init_2(this, p_activity, p_rootViewId)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ViewSwapper__m_setMainViews_1__pA(this int64, p_viewArray int64) int64 {
	var l_viewArray int64 = p_viewArray
	_ = l_viewArray
	ViewSwapper__uset_mainViewArray(this, l_viewArray)
	return 0
	return 0
}
func ViewSwapper__m_setTopViewArray_1__pA(this int64, p_topViewArray int64) int64 {
	var l_topViewArray int64 = p_topViewArray
	_ = l_topViewArray
	ViewSwapper__uset_topViewArray(this, l_topViewArray)
	return 0
	return 0
}
func ViewSwapper__m_setMainView_1__pI(this int64, p_id int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_viewGroup int64 = jm_findViewById_1__hI(ViewSwapper__uget_activity(this), ViewSwapper__uget_rootViewId(this))
	_ = l_viewGroup
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_id != ViewSwapper__uget_currentMainViewId(this)))) {
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N66398 bool = true
			_ = jfirst_N66398
			for {
				if (!jfirst_N66398) {
					l_index = ji((l_index + 1))
				}
				jfirst_N66398 = false
				if (!jt(jb((l_index < jr_alen(ViewSwapper__uget_topViewArray(this)))))) {
					break
				}
				jm_removeView_1__hO(l_viewGroup, jr_aget(ViewSwapper__uget_topViewArray(this), l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N66529 bool = true
			_ = jfirst_N66529
			for {
				if (!jfirst_N66529) {
					l_index = ji((l_index + 1))
				}
				jfirst_N66529 = false
				if (!jt(jb((l_index < jr_alen(ViewSwapper__uget_mainViewArray(this)))))) {
					break
				}
				if jt(jb((l_id != jm_getId_0(jr_aget(ViewSwapper__uget_mainViewArray(this), l_index))))) {
					jm_removeView_1__hO(l_viewGroup, jr_aget(ViewSwapper__uget_mainViewArray(this), l_index))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N66715 bool = true
			_ = jfirst_N66715
			for {
				if (!jfirst_N66715) {
					l_index = ji((l_index + 1))
				}
				jfirst_N66715 = false
				if (!jt(jb((l_index < jr_alen(ViewSwapper__uget_mainViewArray(this)))))) {
					break
				}
				if jt(jb((l_id == jm_getId_0(jr_aget(ViewSwapper__uget_mainViewArray(this), l_index))))) {
					jm_addView_1__hO(l_viewGroup, jr_aget(ViewSwapper__uget_mainViewArray(this), l_index))
					if (jexc != 0) {
						break
					}
					ViewSwapper__uset_currentMainViewId(this, l_id)
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N66929 bool = true
			_ = jfirst_N66929
			for {
				if (!jfirst_N66929) {
					l_index = ji((l_index + 1))
				}
				jfirst_N66929 = false
				if (!jt(jb((l_index < jr_alen(ViewSwapper__uget_topViewArray(this)))))) {
					break
				}
				jm_addView_1__hO(l_viewGroup, jr_aget(ViewSwapper__uget_topViewArray(this), l_index))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}

