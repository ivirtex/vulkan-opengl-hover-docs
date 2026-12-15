[**VkSubmitFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagBits.html) — Bitmask specifying behavior of a submission

Bits which **can** be set in [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html)::`flags`, specifying submission behavior, are:

```c
// Provided by VK_VERSION_1_3
typedef enum VkSubmitFlagBits {
    VK_SUBMIT_PROTECTED_BIT = 0x00000001,
  // Provided by VK_KHR_synchronization2
    VK_SUBMIT_PROTECTED_BIT_KHR = VK_SUBMIT_PROTECTED_BIT,
} VkSubmitFlagBits;
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to VkSubmitFlagBits
typedef VkSubmitFlagBits VkSubmitFlagBitsKHR;
```

## Description

- [VK\_SUBMIT\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagBitsKHR.html) specifies that this batch is a protected submission.

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkSubmitFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlags.html)
