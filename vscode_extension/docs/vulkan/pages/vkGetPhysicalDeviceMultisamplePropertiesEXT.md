[**vkGetPhysicalDeviceMultisamplePropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceMultisamplePropertiesEXT.html) — Report sample count specific multisampling capabilities of a physical device

To query additional multisampling capabilities which **may** be supported for a specific sample count, beyond the minimum capabilities described for [Limits](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits) above, call:

```c
// Provided by VK_EXT_sample_locations
void vkGetPhysicalDeviceMultisamplePropertiesEXT(
    VkPhysicalDevice physicalDevice,
    VkSampleCountFlagBits samples,
    VkMultisamplePropertiesEXT* pMultisampleProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the additional multisampling capabilities.
- `samples` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value specifying the sample count to query capabilities for.
- `pMultisampleProperties` is a pointer to a [VkMultisamplePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultisamplePropertiesEXT.html) structure in which information about additional multisampling capabilities specific to the sample count is returned.

## See Also

[VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html), [VkMultisamplePropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultisamplePropertiesEXT.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html)
