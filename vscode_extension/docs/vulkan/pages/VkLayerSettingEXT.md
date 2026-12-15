[**VkLayerSettingEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingEXT.html) — Specify a layer capability to configure

The values of elements of the [VkLayerSettingsCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingsCreateInfoEXT.html)::`pSettings` array, specifying layer settings to be configured, are:

```c
// Provided by VK_EXT_layer_settings
typedef struct VkLayerSettingEXT {
    const char* pLayerName;
    const char* pSettingName;
    VkLayerSettingTypeEXT type;
    uint32_t valueCount;
    const void* pValues;
} VkLayerSettingEXT;
```

## Members

- `pLayerName` is a pointer to a null-terminated UTF-8 string naming the layer to configure the setting from.
- `pSettingName` is a pointer to a null-terminated UTF-8 string naming the setting to configure. Values of `pSettingName` that are unknown to the layer are ignored.
- `type` is a [VkLayerSettingTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html) value specifying the type of the `pValues` values.
- `valueCount` is the number of values used to configure the layer setting.
- `pValues` is a pointer to an array of `valueCount` values of the type indicated by `type` to configure the layer setting.

## Description

When multiple [VkLayerSettingsCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingsCreateInfoEXT.html) structures are chained and the same `pSettingName` is referenced for the same `pLayerName`, the value of the first reference of the layer setting is used.

### Valid Usage

- If `valueCount` is not `0`, `pValues` **must** be a valid pointer to an array of `valueCount` values of the type indicated by `type`

## See Also

[VK\_EXT\_layer\_settings](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_layer_settings.html), [VkLayerSettingTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingTypeEXT.html), [VkLayerSettingsCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingsCreateInfoEXT.html)
