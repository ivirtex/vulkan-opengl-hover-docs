[**VkStridedDeviceAddressRangeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRangeKHR.html) — Structure specifying a device address range with a stride

A strided device address range is defined by the structure:

```c
// Provided by VK_KHR_copy_memory_indirect, VK_KHR_device_address_commands
typedef struct VkStridedDeviceAddressRangeKHR {
    VkDeviceAddress address;
    VkDeviceSize size;
    VkDeviceSize stride;
} VkStridedDeviceAddressRangeKHR;
```

## Members

- `address` is a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) specifying the start of the range.
- `size` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) specifying the size of the range.
- `stride` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) specifying the stride of elements over the range.

### Valid Usage

- If `size` is not 0, `address` **must** not be 0
- The sum of `address` and `size` **must** be less than or equal to the sum of an address retrieved from a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) and the value of [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`size` used to create that [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html)
- `stride` **must** be less than or equal to `size`

## See Also

[VK\_KHR\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_memory_indirect.html), [VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkBindVertexBuffer3InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindVertexBuffer3InfoKHR.html), [VkCopyMemoryIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectInfoKHR.html), [VkCopyMemoryToImageIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectInfoKHR.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkDrawIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirect2InfoKHR.html), [VkDrawIndirectCount2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirectCount2InfoKHR.html), [vkCmdCopyQueryPoolResultsToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyQueryPoolResultsToMemoryKHR.html)
