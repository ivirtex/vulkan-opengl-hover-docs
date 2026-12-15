[**VkExternalMemoryFeatureFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBits.html) — Bitmask specifying features of an external memory handle type

Bits which **may** be set in [VkExternalMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryProperties.html)::`externalMemoryFeatures`, specifying features of an external memory handle type, are:

```c
// Provided by VK_VERSION_1_1
typedef enum VkExternalMemoryFeatureFlagBits {
    VK_EXTERNAL_MEMORY_FEATURE_DEDICATED_ONLY_BIT = 0x00000001,
    VK_EXTERNAL_MEMORY_FEATURE_EXPORTABLE_BIT = 0x00000002,
    VK_EXTERNAL_MEMORY_FEATURE_IMPORTABLE_BIT = 0x00000004,
  // Provided by VK_KHR_external_memory_capabilities
    VK_EXTERNAL_MEMORY_FEATURE_DEDICATED_ONLY_BIT_KHR = VK_EXTERNAL_MEMORY_FEATURE_DEDICATED_ONLY_BIT,
  // Provided by VK_KHR_external_memory_capabilities
    VK_EXTERNAL_MEMORY_FEATURE_EXPORTABLE_BIT_KHR = VK_EXTERNAL_MEMORY_FEATURE_EXPORTABLE_BIT,
  // Provided by VK_KHR_external_memory_capabilities
    VK_EXTERNAL_MEMORY_FEATURE_IMPORTABLE_BIT_KHR = VK_EXTERNAL_MEMORY_FEATURE_IMPORTABLE_BIT,
} VkExternalMemoryFeatureFlagBits;
```

```c
// Provided by VK_KHR_external_memory_capabilities
// Equivalent to VkExternalMemoryFeatureFlagBits
typedef VkExternalMemoryFeatureFlagBits VkExternalMemoryFeatureFlagBitsKHR;
```

## Description

- [VK\_EXTERNAL\_MEMORY\_FEATURE\_DEDICATED\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) specifies that tensors, images or buffers created with the specified parameters and handle type **must** use the mechanisms defined by [VkMemoryDedicatedRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedRequirements.html) and [VkMemoryDedicatedAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedAllocateInfo.html) or [VkMemoryDedicatedAllocateInfoTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedAllocateInfoTensorARM.html) to create (or import) a dedicated allocation for the tensor, image or buffer.
- [VK\_EXTERNAL\_MEMORY\_FEATURE\_EXPORTABLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) specifies that handles of this type **can** be exported from Vulkan memory objects.
- [VK\_EXTERNAL\_MEMORY\_FEATURE\_IMPORTABLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) specifies that handles of this type **can** be imported as Vulkan memory objects.

Because their semantics in external APIs roughly align with that of an image or buffer with a dedicated allocation in Vulkan, implementations are **required** to report [VK\_EXTERNAL\_MEMORY\_FEATURE\_DEDICATED\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) for the following external handle types:

- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_D3D11\_TEXTURE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_D3D11\_TEXTURE\_KMT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_D3D12\_RESOURCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) for images only
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_SCREEN\_BUFFER\_BIT\_QNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) for images only
- [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLTEXTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)

Implementations **must** not report [VK\_EXTERNAL\_MEMORY\_FEATURE\_DEDICATED\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) for buffers with external handle type [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html). Implementations **must** not report [VK\_EXTERNAL\_MEMORY\_FEATURE\_DEDICATED\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) for buffers with external handle type [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_SCREEN\_BUFFER\_BIT\_QNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html). Implementations **must** not report [VK\_EXTERNAL\_MEMORY\_FEATURE\_DEDICATED\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBitsKHR.html) for tensors, images or buffers with external handle type [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_ALLOCATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), or [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_HOST\_MAPPED\_FOREIGN\_MEMORY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html).

## See Also

[VK\_KHR\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_capabilities.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkExternalMemoryFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlags.html)
