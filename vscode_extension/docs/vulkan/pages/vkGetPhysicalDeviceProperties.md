[**vkGetPhysicalDeviceProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties.html) — Returns properties of a physical device

To query general properties of physical devices once enumerated, call:

> This functionality is superseded by [vkGetPhysicalDeviceProperties2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkGetPhysicalDeviceProperties2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdp2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkGetPhysicalDeviceProperties(
    VkPhysicalDevice                            physicalDevice,
    VkPhysicalDeviceProperties*                 pProperties);
```

## Parameters

- `physicalDevice` is the handle to the physical device whose properties will be queried.
- `pProperties` is a pointer to a [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html) structure in which properties are returned.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)
