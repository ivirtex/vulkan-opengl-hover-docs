[**VkPhysicalDeviceToolProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceToolProperties.html) — Structure providing information about an active tool

The [VkPhysicalDeviceToolProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceToolProperties.html) structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkPhysicalDeviceToolProperties {
    VkStructureType sType;
    void* pNext;
    char name[VK_MAX_EXTENSION_NAME_SIZE];
    char version[VK_MAX_EXTENSION_NAME_SIZE];
    VkToolPurposeFlags purposes;
    char description[VK_MAX_DESCRIPTION_SIZE];
    char layer[VK_MAX_EXTENSION_NAME_SIZE];
} VkPhysicalDeviceToolProperties;
```

```c
// Provided by VK_EXT_tooling_info
// Equivalent to VkPhysicalDeviceToolProperties
typedef VkPhysicalDeviceToolProperties VkPhysicalDeviceToolPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `name` is a null-terminated UTF-8 string containing the name of the tool.
- `version` is a null-terminated UTF-8 string containing the version of the tool.
- `purposes` is a bitmask of [VkToolPurposeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html) which is populated with purposes supported by the tool.
- `description` is a null-terminated UTF-8 string containing a description of the tool.
- `layer` is a null-terminated UTF-8 string containing the name of the layer implementing the tool, if the tool is implemented in a layer - otherwise it **may** be an empty string.

## See Also

[VK\_EXT\_tooling\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_tooling_info.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkToolPurposeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlags.html), [vkGetPhysicalDeviceToolProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceToolProperties.html), [vkGetPhysicalDeviceToolProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceToolProperties.html)
