[**VkInstanceCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlagBits.html) — Bitmask specifying behavior of the instance

```c
// Provided by VK_VERSION_1_0
typedef enum VkInstanceCreateFlagBits {
  // Provided by VK_KHR_portability_enumeration
    VK_INSTANCE_CREATE_ENUMERATE_PORTABILITY_BIT_KHR = 0x00000001,
} VkInstanceCreateFlagBits;
```

## Description

- [VK\_INSTANCE\_CREATE\_ENUMERATE\_PORTABILITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlagBits.html) specifies that the instance will enumerate available Vulkan Portability-compliant physical devices and groups in addition to the Vulkan physical devices and groups that are enumerated by default.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkInstanceCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlags.html)
