package manager

import (
	"fmt"
	"testing"

	gomock "github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"github.com/camptocamp/bivac/mocks"
	"github.com/camptocamp/bivac/pkg/volume"
)

func TestRunCmdSubstitutesVolumePathPerContainer(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	mockOrchestrator := mocks.NewMockOrchestrator(mockCtrl)

	v := &volume.Volume{Name: "foo", Logs: make(map[string]string)}
	c1 := &volume.MountedVolume{ContainerID: "c1", Path: "/data1"}
	c2 := &volume.MountedVolume{ContainerID: "c2", Path: "/data2"}

	mockOrchestrator.EXPECT().GetContainersMountingVolume(v).Return([]*volume.MountedVolume{c1, c2}, nil)
	mockOrchestrator.EXPECT().ContainerExec(c1, []string{"bash", "-c", "ls /data1"}).Return("", fmt.Errorf("exec failed"))
	mockOrchestrator.EXPECT().ContainerExec(c2, []string{"bash", "-c", "ls /data2"}).Return("ok", nil)

	err := RunCmd(Provider{}, mockOrchestrator, v, "ls $volume", "precmd")
	assert.Nil(t, err)
}

func TestGetProviderSubstitutesVolumePathPerContainer(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	mockOrchestrator := mocks.NewMockOrchestrator(mockCtrl)

	providers := Providers{Providers: map[string]Provider{
		"foo": Provider{Name: "foo", DetectionCmd: "test -d $volume/foo", BackupDir: "dump"},
	}}
	v := &volume.Volume{Name: "foo"}
	c1 := &volume.MountedVolume{ContainerID: "c1", Path: "/data1"}
	c2 := &volume.MountedVolume{ContainerID: "c2", Path: "/data2"}

	mockOrchestrator.EXPECT().GetContainersMountingVolume(v).Return([]*volume.MountedVolume{c1, c2}, nil)
	mockOrchestrator.EXPECT().ContainerExec(c1, []string{"bash", "-c", "(test -d /data1/foo && echo 'foo') || true"}).Return("", fmt.Errorf("exec failed"))
	mockOrchestrator.EXPECT().ContainerExec(c2, []string{"bash", "-c", "(test -d /data2/foo && echo 'foo') || true"}).Return("foo\n", nil)

	p, err := providers.GetProvider(mockOrchestrator, v)
	assert.Nil(t, err)
	assert.Equal(t, "foo", p.Name)
	assert.Equal(t, "dump", v.BackupDir)
}
