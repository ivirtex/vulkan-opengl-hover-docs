[**VkExternalMemoryFeatureFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsNV.html) — Bitmask specifying external memory features

Bits which **can** be set in [VkExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatPropertiesNV.html)::`externalMemoryFeatures`, indicating properties of the external memory handle type, are:

```c
// Provided by VK_NV_external_memory_capabilities
typedef enum VkExternalMemoryFeatureFlagBitsNV {
    VK_EXTERNAL_MEMORY_FEATURE_DEDICATED_ONLY_BIT_NV = 0x00000001,
    VK_EXTERNAL_MEMORY_FEATURE_EXPORTABLE_BIT_NV = 0x00000002,
    VK_EXTERNAL_MEMORY_FEATURE_IMPORTABLE_BIT_NV = 0x00000004,
} VkExternalMemoryFeatureFlagBitsNV;
```

## Description

- [VK\_EXTERNAL\_MEMORY\_FEATURE\_DEDICATED\_ONLY\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsNV.html) specifies that external memory of the specified type **must** be created as a dedicated allocation when used in the manner specified.
- [VK\_EXTERNAL\_MEMORY\_FEATURE\_EXPORTABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsNV.html) specifies that the implementation supports exporting handles of the specified type.
- [VK\_EXTERNAL\_MEMORY\_FEATURE\_IMPORTABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsNV.html) specifies that the implementation supports importing handles of the specified type.

## See Also

[VK\_NV\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory_capabilities.html), [VkExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatPropertiesNV.html), [VkExternalMemoryFeatureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagsNV.html), [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html)
