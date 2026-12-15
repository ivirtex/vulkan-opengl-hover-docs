[**VkLayerSettingsCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingsCreateInfoEXT.html) — Specify layer capabilities for a Vulkan instance

To create a Vulkan instance with a specific configuration of layer settings, add [VkLayerSettingsCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingsCreateInfoEXT.html) structures to the `pNext` chain of the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) structure, specifying the settings to be configured.

```c
// Provided by VK_EXT_layer_settings
typedef struct VkLayerSettingsCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t settingCount;
    const VkLayerSettingEXT* pSettings;
} VkLayerSettingsCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `settingCount` is the number of settings to configure.
- `pSettings` is a pointer to an array of `settingCount` [VkLayerSettingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingEXT.html) values specifying the settings to be configured.

## See Also

[VK\_EXT\_layer\_settings](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_layer_settings.html), [VkLayerSettingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
