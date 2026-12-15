[**VkSemaphoreImportFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBits.html) — Bitmask specifying additional parameters of semaphore payload import

Bits which **can** be set in

- [VkImportSemaphoreWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreWin32HandleInfoKHR.html)::`flags`
- [VkImportSemaphoreFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreFdInfoKHR.html)::`flags`
- [VkImportSemaphoreZirconHandleInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreZirconHandleInfoFUCHSIA.html)::`flags`

specifying additional parameters of a semaphore import operation are:

```c
// Provided by VK_VERSION_1_1
typedef enum VkSemaphoreImportFlagBits {
    VK_SEMAPHORE_IMPORT_TEMPORARY_BIT = 0x00000001,
  // Provided by VK_KHR_external_semaphore
    VK_SEMAPHORE_IMPORT_TEMPORARY_BIT_KHR = VK_SEMAPHORE_IMPORT_TEMPORARY_BIT,
} VkSemaphoreImportFlagBits;
```

```c
// Provided by VK_KHR_external_semaphore
// Equivalent to VkSemaphoreImportFlagBits
typedef VkSemaphoreImportFlagBits VkSemaphoreImportFlagBitsKHR;
```

## Description

These bits have the following meanings:

- [VK\_SEMAPHORE\_IMPORT\_TEMPORARY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBitsKHR.html) specifies that the semaphore payload will be imported only temporarily, as described in [Importing Semaphore Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-importing), regardless of the permanence of `handleType`.

## See Also

[VK\_KHR\_external\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkSemaphoreImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlags.html)
