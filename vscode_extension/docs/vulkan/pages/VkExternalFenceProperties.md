[**VkExternalFenceProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceProperties.html) — Structure describing supported external fence handle features

The `VkExternalFenceProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkExternalFenceProperties {
    VkStructureType sType;
    void* pNext;
    VkExternalFenceHandleTypeFlags exportFromImportedHandleTypes;
    VkExternalFenceHandleTypeFlags compatibleHandleTypes;
    VkExternalFenceFeatureFlags externalFenceFeatures;
} VkExternalFenceProperties;
```

```c
// Provided by VK_KHR_external_fence_capabilities
// Equivalent to VkExternalFenceProperties
typedef VkExternalFenceProperties VkExternalFencePropertiesKHR;
```

## Members

- `exportFromImportedHandleTypes` is a bitmask of [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) indicating which types of imported handle `handleType` **can** be exported from.
- `compatibleHandleTypes` is a bitmask of [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) specifying handle types which **can** be specified at the same time as `handleType` when creating a fence.
- `externalFenceFeatures` is a bitmask of [VkExternalFenceFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceFeatureFlagBits.html) indicating the features of `handleType`.

## Description

If `handleType` is not supported by the implementation, then [VkExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceProperties.html)::`externalFenceFeatures` will be zero.

## See Also

[VK\_KHR\_external\_fence\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_capabilities.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkExternalFenceFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceFeatureFlags.html), [VkExternalFenceHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalFenceProperties.html), [vkGetPhysicalDeviceExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalFenceProperties.html)
