[**VkFenceImportFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBits.html) — Bitmask specifying additional parameters of fence payload import

Bits which **can** be set in

- [VkImportFenceWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceWin32HandleInfoKHR.html)::`flags`
- [VkImportFenceFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceFdInfoKHR.html)::`flags`

specifying additional parameters of a fence import operation are:

```c
// Provided by VK_VERSION_1_1
typedef enum VkFenceImportFlagBits {
    VK_FENCE_IMPORT_TEMPORARY_BIT = 0x00000001,
  // Provided by VK_KHR_external_fence
    VK_FENCE_IMPORT_TEMPORARY_BIT_KHR = VK_FENCE_IMPORT_TEMPORARY_BIT,
} VkFenceImportFlagBits;
```

```c
// Provided by VK_KHR_external_fence
// Equivalent to VkFenceImportFlagBits
typedef VkFenceImportFlagBits VkFenceImportFlagBitsKHR;
```

## Description

- [VK\_FENCE\_IMPORT\_TEMPORARY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBitsKHR.html) specifies that the fence payload will be imported only temporarily, as described in [Importing Fence Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-importing), regardless of the permanence of `handleType`.

## See Also

[VK\_KHR\_external\_fence](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkFenceImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlags.html)
