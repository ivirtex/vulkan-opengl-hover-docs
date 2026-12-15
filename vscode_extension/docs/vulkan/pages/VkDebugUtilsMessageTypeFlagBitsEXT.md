[**VkDebugUtilsMessageTypeFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) — Bitmask specifying which types of events cause a debug messenger callback

Bits which **can** be set in [VkDebugUtilsMessengerCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCreateInfoEXT.html)::`messageType`, specifying event types which cause a debug messenger to call the callback, are:

```c
// Provided by VK_EXT_debug_utils
typedef enum VkDebugUtilsMessageTypeFlagBitsEXT {
    VK_DEBUG_UTILS_MESSAGE_TYPE_GENERAL_BIT_EXT = 0x00000001,
    VK_DEBUG_UTILS_MESSAGE_TYPE_VALIDATION_BIT_EXT = 0x00000002,
    VK_DEBUG_UTILS_MESSAGE_TYPE_PERFORMANCE_BIT_EXT = 0x00000004,
  // Provided by VK_EXT_device_address_binding_report
    VK_DEBUG_UTILS_MESSAGE_TYPE_DEVICE_ADDRESS_BINDING_BIT_EXT = 0x00000008,
} VkDebugUtilsMessageTypeFlagBitsEXT;
```

## Description

- [VK\_DEBUG\_UTILS\_MESSAGE\_TYPE\_GENERAL\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) specifies that some general event has occurred. This is typically a non-specification, non-performance event.
- [VK\_DEBUG\_UTILS\_MESSAGE\_TYPE\_VALIDATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) specifies that something has occurred during validation against the Vulkan specification that may indicate invalid behavior.
- [VK\_DEBUG\_UTILS\_MESSAGE\_TYPE\_PERFORMANCE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) specifies a potentially non-optimal use of Vulkan, e.g. using [vkCmdClearColorImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearColorImage.html) when setting [VkAttachmentDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription.html)::`loadOp` to [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) would have worked.
- [VK\_DEBUG\_UTILS\_MESSAGE\_TYPE\_DEVICE\_ADDRESS\_BINDING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) specifies that the implementation has modified the set of GPU-visible virtual addresses associated with a Vulkan object.

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkDebugUtilsMessageTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagsEXT.html)
