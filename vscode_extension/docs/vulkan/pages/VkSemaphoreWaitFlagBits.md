[**VkSemaphoreWaitFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBits.html) — Bitmask specifying additional parameters of a semaphore wait operation

Bits which **can** be set in [VkSemaphoreWaitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitInfo.html)::`flags`, specifying additional parameters of a semaphore wait operation, are:

```c
// Provided by VK_VERSION_1_2
typedef enum VkSemaphoreWaitFlagBits {
    VK_SEMAPHORE_WAIT_ANY_BIT = 0x00000001,
  // Provided by VK_KHR_timeline_semaphore
    VK_SEMAPHORE_WAIT_ANY_BIT_KHR = VK_SEMAPHORE_WAIT_ANY_BIT,
} VkSemaphoreWaitFlagBits;
```

```c
// Provided by VK_KHR_timeline_semaphore
// Equivalent to VkSemaphoreWaitFlagBits
typedef VkSemaphoreWaitFlagBits VkSemaphoreWaitFlagBitsKHR;
```

## Description

- [VK\_SEMAPHORE\_WAIT\_ANY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBitsKHR.html) specifies that the semaphore wait condition is that at least one of the semaphores in `VkSemaphoreWaitInfo`::`pSemaphores` has reached the value specified by the corresponding element of `VkSemaphoreWaitInfo`::`pValues`. If [VK\_SEMAPHORE\_WAIT\_ANY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBitsKHR.html) is not set, the semaphore wait condition is that all of the semaphores in `VkSemaphoreWaitInfo`::`pSemaphores` have reached the value specified by the corresponding element of `VkSemaphoreWaitInfo`::`pValues`.

## See Also

[VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkSemaphoreWaitFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlags.html)
