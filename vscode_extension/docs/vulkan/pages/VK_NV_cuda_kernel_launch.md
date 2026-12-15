[**VK_NV_cuda_kernel_launch**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html) — device extension

## Description

Interoperability between APIs can sometimes create additional overhead depending on the platform used. This extension targets deployment of existing CUDA kernels via Vulkan, with a way to directly upload PTX kernels and dispatch the kernels from Vulkan’s command buffer without the need to use interoperability between the Vulkan and CUDA contexts. However, we do encourage actual development using the native CUDA runtime for the purpose of debugging and profiling.

The application will first have to create a CUDA module using [vkCreateCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html) then create the CUDA function entry point with [vkCreateCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaFunctionNV.html).

Then in order to dispatch this function, the application will create a command buffer where it will launch the kernel with [vkCmdCudaLaunchKernelNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCudaLaunchKernelNV.html).

When done, the application will then destroy the function handle, as well as the CUDA module handle with [vkDestroyCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaFunctionNV.html) and [vkDestroyCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaModuleNV.html).

To reduce the impact of compilation time, this extension offers the capability to return a binary cache from the PTX that was provided. For this, a first query for the required cache size is made with [vkGetCudaModuleCacheNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCudaModuleCacheNV.html) with a `NULL` pointer to a buffer and with a valid pointer receiving the size; then another call of the same function with a valid pointer to a buffer to retrieve the data. The resulting cache could then be used later for further runs of this application by sending this cache instead of the PTX code (using the same [vkCreateCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html)), thus significantly speeding up the initialization of the CUDA module.

As with [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html), the binary cache depends on the hardware architecture. The application must assume the cache might fail, and need to handle falling back to the original PTX code as necessary. Most often, the cache will succeed if the same GPU driver and architecture is used between the cache generation from PTX and the use of this cache. In the event of a new driver version, or if using a different GPU architecture, the cache is likely to become invalid.

## New Object Types

- [VkCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionNV.html)
- [VkCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html)

## New Commands

- [vkCmdCudaLaunchKernelNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCudaLaunchKernelNV.html)
- [vkCreateCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaFunctionNV.html)
- [vkCreateCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html)
- [vkDestroyCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaFunctionNV.html)
- [vkDestroyCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaModuleNV.html)
- [vkGetCudaModuleCacheNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCudaModuleCacheNV.html)

## New Structures

- [VkCudaFunctionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionCreateInfoNV.html)
- [VkCudaLaunchInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaLaunchInfoNV.html)
- [VkCudaModuleCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleCreateInfoNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCudaKernelLaunchFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCudaKernelLaunchFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceCudaKernelLaunchPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCudaKernelLaunchPropertiesNV.html)

## New Enum Constants

- `VK_NV_CUDA_KERNEL_LAUNCH_EXTENSION_NAME`
- `VK_NV_CUDA_KERNEL_LAUNCH_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_CUDA\_FUNCTION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
  - [VK\_OBJECT\_TYPE\_CUDA\_MODULE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_CUDA\_FUNCTION\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_CUDA\_LAUNCH\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_CUDA\_MODULE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_CUDA\_KERNEL\_LAUNCH\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_CUDA\_KERNEL\_LAUNCH\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html) is supported:

- Extending [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html):

  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_CUDA\_FUNCTION\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_CUDA\_MODULE\_NV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
