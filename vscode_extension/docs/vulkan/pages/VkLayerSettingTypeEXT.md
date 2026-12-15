[**VkLayerSettingTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) — Type of the values that can be passed to a layer

Possible values of [VkLayerSettingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingEXT.html)::`type`, specifying the type of the data returned in [VkLayerSettingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingEXT.html)::`pValues`, are:

```c
// Provided by VK_EXT_layer_settings
typedef enum VkLayerSettingTypeEXT {
    VK_LAYER_SETTING_TYPE_BOOL32_EXT = 0,
    VK_LAYER_SETTING_TYPE_INT32_EXT = 1,
    VK_LAYER_SETTING_TYPE_INT64_EXT = 2,
    VK_LAYER_SETTING_TYPE_UINT32_EXT = 3,
    VK_LAYER_SETTING_TYPE_UINT64_EXT = 4,
    VK_LAYER_SETTING_TYPE_FLOAT32_EXT = 5,
    VK_LAYER_SETTING_TYPE_FLOAT64_EXT = 6,
    VK_LAYER_SETTING_TYPE_STRING_EXT = 7,
} VkLayerSettingTypeEXT;
```

## Description

- [VK\_LAYER\_SETTING\_TYPE\_BOOL32\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html).
- [VK\_LAYER\_SETTING\_TYPE\_INT32\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is signed 32-bit integer.
- [VK\_LAYER\_SETTING\_TYPE\_INT64\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is signed 64-bit integer.
- [VK\_LAYER\_SETTING\_TYPE\_UINT32\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is unsigned 32-bit integer.
- [VK\_LAYER\_SETTING\_TYPE\_UINT64\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is unsigned 64-bit integer.
- [VK\_LAYER\_SETTING\_TYPE\_FLOAT32\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is 32-bit floating-point.
- [VK\_LAYER\_SETTING\_TYPE\_FLOAT64\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is 64-bit floating-point.
- [VK\_LAYER\_SETTING\_TYPE\_STRING\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) specifies that the layer setting’s type is a pointer to a null-terminated UTF-8 string.

## See Also

[VK\_EXT\_layer\_settings](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_layer_settings.html), [VkLayerSettingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingEXT.html)
