[**VkPhysicalDeviceVulkan11Properties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html) — Structure specifying physical device properties for functionality promoted to Vulkan 1.1

The `VkPhysicalDeviceVulkan11Properties` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkPhysicalDeviceVulkan11Properties {
    VkStructureType sType;
    void* pNext;
    uint8_t deviceUUID[VK_UUID_SIZE];
    uint8_t driverUUID[VK_UUID_SIZE];
    uint8_t deviceLUID[VK_LUID_SIZE];
    uint32_t deviceNodeMask;
    VkBool32 deviceLUIDValid;
    uint32_t subgroupSize;
    VkShaderStageFlags subgroupSupportedStages;
    VkSubgroupFeatureFlags subgroupSupportedOperations;
    VkBool32 subgroupQuadOperationsInAllStages;
    VkPointClippingBehavior pointClippingBehavior;
    uint32_t maxMultiviewViewCount;
    uint32_t maxMultiviewInstanceIndex;
    VkBool32 protectedNoFault;
    uint32_t maxPerSetDescriptors;
    VkDeviceSize maxMemoryAllocationSize;
} VkPhysicalDeviceVulkan11Properties;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `deviceUUID` is an array of [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) `uint8_t` values representing a universally unique identifier for the device.
- `driverUUID` is an array of [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) `uint8_t` values representing a universally unique identifier for the driver build in use by the device.
- `deviceLUID` is an array of [VK\_LUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUID_SIZE.html) `uint8_t` values representing a locally unique identifier for the device.
- `deviceNodeMask` is a `uint32_t` bitfield identifying the node within a linked device adapter corresponding to the device.
- `deviceLUIDValid` is a boolean value that will be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if `deviceLUID` contains a valid LUID and `deviceNodeMask` contains a valid node mask, and [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) if they do not.

<!--THE END-->

- `subgroupSize` is the default number of invocations in each subgroup. `subgroupSize` is at least 1 if any of the physical device’s queues support [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html). `subgroupSize` is a power-of-two.
- `subgroupSupportedStages` is a bitfield of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) describing the shader stages that [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) with [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) are supported in. `subgroupSupportedStages` will have the [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) bit set if any of the physical device’s queues support [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
- `subgroupSupportedOperations` is a bitmask of [VkSubgroupFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifying the sets of [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) with [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) supported on this device. `subgroupSupportedOperations` will have the [VK\_SUBGROUP\_FEATURE\_BASIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) bit set if any of the physical device’s queues support [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
- `subgroupQuadOperationsInAllStages` is a boolean specifying whether [quad group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-quad-operations) are available in all stages, or are restricted to fragment and compute stages.
- `pointClippingBehavior` is a [VkPointClippingBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehavior.html) value specifying the point clipping behavior supported by the implementation.
- `maxMultiviewViewCount` is one greater than the maximum view index that **can** be used in a subpass.
- `maxMultiviewInstanceIndex` is the maximum valid value of instance index allowed to be generated by a drawing command recorded within a subpass of a multiview render pass instance.
- `protectedNoFault` specifies how an implementation behaves when an application attempts to write to unprotected memory in a protected queue operation, read from protected memory in an unprotected queue operation, or perform a query in a protected queue operation. If this limit is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), such writes will be discarded or have [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) written; reads and queries will return [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison). If this limit is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), applications **must** not perform these operations. See [\[memory-protected-access-rules\]](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-protected-access-rules) for more information.
- `maxPerSetDescriptors` is a maximum number of descriptors (summed over all descriptor types) in a single descriptor set that is guaranteed to satisfy any implementation-dependent constraints on the size of a descriptor set itself. Applications **can** query whether a descriptor set that goes beyond this limit is supported using [vkGetDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutSupport.html).
- `maxMemoryAllocationSize` is the maximum size of a memory allocation that **can** be created, even if there is more space available in the heap. If [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html)::`allocationSize` is larger the error [VK\_ERROR\_OUT\_OF\_DEVICE\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **may** be returned.

If the `VkPhysicalDeviceVulkan11Properties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

These properties correspond to Vulkan 1.1 functionality.

The members of `VkPhysicalDeviceVulkan11Properties` have the same values as the corresponding members of [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html), [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html), [VkPhysicalDevicePointClippingProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePointClippingProperties.html), [VkPhysicalDeviceMultiviewProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiviewProperties.html), [VkPhysicalDeviceProtectedMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProtectedMemoryProperties.html), and [VkPhysicalDeviceMaintenance3Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance3Properties.html).

> The `subgroupSupportedStages`, `subgroupSupportedOperations`, and `subgroupQuadOperationsInAllStages` members of this structure correspond respectively to the [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`supportedStages`, [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`supportedOperations`, and [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`quadOperationsInAllStages` members, but add the `subgroup` prefix to the member name.

## See Also

[VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkPointClippingBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehavior.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubgroupFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlags.html)
