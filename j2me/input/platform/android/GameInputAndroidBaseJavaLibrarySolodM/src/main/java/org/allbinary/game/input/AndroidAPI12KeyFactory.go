// Generated Code Do Not Modify
// jpackage org.allbinary.game.input
// jclass AndroidAPI12KeyFactory extends AndroidAPI9KeyFactory
var AndroidAPI12KeyFactory__sinit int64 = 0
var AndroidAPI12KeyFactory__sv_instance12 int64 = 0
func AndroidAPI12KeyFactory__sget_instance12() int64 {
	AndroidAPI12KeyFactory__clinit()
	return AndroidAPI12KeyFactory__sv_instance12
	return 0
}
func AndroidAPI12KeyFactory__sset_instance12(v int64) int64 {
	AndroidAPI12KeyFactory__clinit()
	AndroidAPI12KeyFactory__sv_instance12 = v
	return v
	return 0
}
func AndroidAPI12KeyFactory__clinit() int64 {
	if (AndroidAPI12KeyFactory__sinit != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__sinit = 1
	AndroidAPI9KeyFactory__clinit()
	AndroidAPI12KeyFactory__sv_instance12 = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func AndroidAPI12KeyFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidAPI12KeyFactory__s_getAPI12Instance_0() int64 {
	AndroidAPI12KeyFactory__clinit()
	if jt(jb((AndroidAPI12KeyFactory__sget_instance12() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))) {
		AndroidAPI12KeyFactory__sset_instance12(AndroidAPI12KeyFactory__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return AndroidAPI12KeyFactory__sget_instance12()
	return 0
	return 0
}
func AndroidAPI12KeyFactory__init_0(this int64) int64 {
	AndroidAPI9KeyFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__initFields(this)
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_1(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_1(), jr_literal(&jls_abd38ce3a32e, "BUTTON 1")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_10(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_10(), jr_literal(&jls_bbee76f9fc98, "BUTTON 10")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_11(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_11(), jr_literal(&jls_9719160736d6, "BUTTON 11")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_12(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_12(), jr_literal(&jls_343ada7ad297, "BUTTON 12")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_13(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_13(), jr_literal(&jls_d601d3681f1c, "BUTTON 13")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_14(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_14(), jr_literal(&jls_332cab9e9a69, "BUTTON 14")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_15(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_15(), jr_literal(&jls_cb9a40b6f6a4, "BUTTON 15")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_16(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_16(), jr_literal(&jls_2d7811862ab2, "BUTTON 16")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_2(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_2(), jr_literal(&jls_eb99be484c60, "BUTTON 2")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_3(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_3(), jr_literal(&jls_829b7c1a8269, "BUTTON 3")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_4(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_4(), jr_literal(&jls_8e1ccb76690b, "BUTTON 4")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_5(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_5(), jr_literal(&jls_9043d7cd893c, "BUTTON 5")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_6(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_6(), jr_literal(&jls_1b1d82822fe5, "BUTTON 6")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_7(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_7(), jr_literal(&jls_7c4c4a79902f, "BUTTON 7")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_8(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_8(), jr_literal(&jls_1f6a59914e63, "BUTTON 8")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI12KeyFactory__uset_KEYCODE_BUTTON_9(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_9(), jr_literal(&jls_aa4c12278e2d, "BUTTON 9")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidAPI12KeyFactory__new_0() int64 {
	AndroidAPI12KeyFactory__clinit()
	var this int64 = jnew(jcid_AndroidAPI12KeyFactory, jsize_AndroidAPI12KeyFactory)
	_ = this
	AndroidAPI12KeyFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_abd38ce3a32e int64 = 0
var jls_bbee76f9fc98 int64 = 0
var jls_9719160736d6 int64 = 0
var jls_343ada7ad297 int64 = 0
var jls_d601d3681f1c int64 = 0
var jls_332cab9e9a69 int64 = 0
var jls_cb9a40b6f6a4 int64 = 0
var jls_2d7811862ab2 int64 = 0
var jls_eb99be484c60 int64 = 0
var jls_829b7c1a8269 int64 = 0
var jls_8e1ccb76690b int64 = 0
var jls_9043d7cd893c int64 = 0
var jls_1b1d82822fe5 int64 = 0
var jls_7c4c4a79902f int64 = 0
var jls_1f6a59914e63 int64 = 0
var jls_aa4c12278e2d int64 = 0

