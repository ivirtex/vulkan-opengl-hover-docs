[**VkHdrSmpteSt209450PowerPreferenceGOOGLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450PowerPreferenceGOOGLE.html) — Power preference for SMPTE ST 2094-50 dynamic metadata tone mapping

Possible values of [VkHdrSmpteSt209450GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450GOOGLE.html)::`powerPreference`, specifying trade-off between color accuracy and power consumption, are:

```c
// Provided by VK_GOOGLE_hdr_smpte_st_209450_metadata
typedef enum VkHdrSmpteSt209450PowerPreferenceGOOGLE {
    VK_HDR_SMPTE_ST_209450_POWER_PREFERENCE_COLOR_ACCURACY_GOOGLE = 0,
    VK_HDR_SMPTE_ST_209450_POWER_PREFERENCE_LOW_POWER_GOOGLE = 1,
} VkHdrSmpteSt209450PowerPreferenceGOOGLE;
```

## Description

- [VK\_HDR\_SMPTE\_ST\_209450\_POWER\_PREFERENCE\_COLOR\_ACCURACY\_GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450PowerPreferenceGOOGLE.html) specifies that the implementation must use the tone mapping algorithm specified in Annex A of SMPTE ST 2094-50.
- [VK\_HDR\_SMPTE\_ST\_209450\_POWER\_PREFERENCE\_LOW\_POWER\_GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450PowerPreferenceGOOGLE.html) specifies that the implementation may use simplified tone mapping algorithms to reduce power consumption, while still maintaining accuracy for grayscale content and providing reasonable behavior for color content.

## See Also

[VK\_GOOGLE\_hdr\_smpte\_st\_209450\_metadata](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_hdr_smpte_st_209450_metadata.html), [VkHdrSmpteSt209450GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450GOOGLE.html)
