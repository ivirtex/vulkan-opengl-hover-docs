[**VkCopyMemoryIndirectCommandKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryIndirectCommandKHR.html) — Structure specifying indirect memory region copy operation

The structure describing source and destination memory regions, `VkCopyMemoryIndirectCommandKHR` is defined as:

```c
// Provided by VK_KHR_copy_memory_indirect
typedef struct VkCopyMemoryIndirectCommandKHR {
    VkDeviceAddress srcAddress;
    VkDeviceAddress dstAddress;
    VkDeviceSize size;
} VkCopyMemoryIndirectCommandKHR;
```

```c
// Provided by VK_NV_copy_memory_indirect
// Equivalent to VkCopyMemoryIndirectCommandKHR
typedef VkCopyMemoryIndirectCommandKHR VkCopyMemoryIndirectCommandNV;
```

## Members

- `srcAddress` is the starting address of the source device memory to copy from.
- `dstAddress` is the starting address of the destination device memory to copy to.
- `size` is the size of the copy in bytes.

### Valid Usage

- The `srcAddress` **must** be 4 byte aligned
- The `dstAddress` **must** be 4 byte aligned
- The `size` **must** be 4 byte aligned
- The memory in range \[`srcAddress`, `srcAddress` + `size` - 1] **must** be within the bounds of the memory allocation backing `srcAddress`
- The memory in range \[`dstAddress`, `dstAddress` + `size` - 1] **must** be within the bounds of the memory allocation backing `dstAddress`
- The range of memory defined by `srcAddress` and `size` **must** be a device address range allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- The range of memory defined by `dstAddress` and `size` **must** be a device address range allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set

## See Also

[VK\_KHR\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_memory_indirect.html), [VK\_NV\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_copy_memory_indirect.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
