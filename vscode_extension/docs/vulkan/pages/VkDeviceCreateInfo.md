[**VkDeviceCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) — Structure specifying parameters of a newly created device

The `VkDeviceCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDeviceCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkDeviceCreateFlags flags;
    uint32_t queueCreateInfoCount;
    const VkDeviceQueueCreateInfo* pQueueCreateInfos;
    // enabledLayerCount is legacy and not used
    uint32_t enabledLayerCount;
    // ppEnabledLayerNames is legacy and not used
    const char* const* ppEnabledLayerNames;
    uint32_t enabledExtensionCount;
    const char* const* ppEnabledExtensionNames;
    const VkPhysicalDeviceFeatures* pEnabledFeatures;
} VkDeviceCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `queueCreateInfoCount` is the unsigned integer size of the `pQueueCreateInfos` array. Refer to the [Queue Creation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-queue-creation) section below for further details.
- `pQueueCreateInfos` is a pointer to an array of [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) structures describing the queues that are requested to be created along with the logical device. Refer to the [Queue Creation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-queue-creation) section below for further details.
- `enabledLayerCount` is legacy and not used. Implementations **must** not access this parameter. It **must** be 0. See [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-devicelayers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-devicelayers).
- `ppEnabledLayerNames` is legacy and not used. Implementations **must** not access this parameter. It **must** be `NULL`. See [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-devicelayers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-devicelayers).
- `enabledExtensionCount` is the number of device extensions to enable.
- `ppEnabledExtensionNames` is a pointer to an array of `enabledExtensionCount` null-terminated UTF-8 strings containing the names of extensions to enable for the created device. See the [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-extensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-extensions) section for further details.
- `pEnabledFeatures` is `NULL` or a pointer to a [VkPhysicalDeviceFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures.html) structure containing boolean indicators of all the features to be enabled. Refer to the [Features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features) section for further details. This field is legacy. See [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdp2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdp2).

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDeviceCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateFlags.html), [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html), [VkPhysicalDeviceFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateDevice](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDevice.html)
